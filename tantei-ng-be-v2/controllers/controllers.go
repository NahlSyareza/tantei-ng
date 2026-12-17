package controllers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"tantei-ng-be-v2/authentication"
	"tantei-ng-be-v2/db"
	"tantei-ng-be-v2/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

const UnauthorizedMessage string = "Unauthorized!"
const InternalServerErrorMessage string = "Internal server error"

func duval(structure any) []byte {
	bytes, err := json.Marshal(structure)

	if err != nil {
		panic(err)
	}

	return bytes
}

func camino(rBody io.ReadCloser, structurePointer any) error {
	body, err := io.ReadAll(rBody)

	if err != nil {
		return err
	}

	err = json.Unmarshal(body, structurePointer)

	if err != nil {
		return err
	}

	return nil
}

func deSanta(hexOid string, oidRet *bson.ObjectID) error {
	o, err := bson.ObjectIDFromHex(hexOid)

	if err != nil {
		panic(err)
	}

	*oidRet = o

	return nil
}

func AccountRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	type Res struct {
		Message string `json:"message"`
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		panic(err)
	}

	var doc models.AccountSchema

	err = json.Unmarshal(body, &doc)

	if err != nil {
		panic(err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(doc.Password), 12)

	doc.Password = string(hashedPassword)

	col := db.Collection("accounts")

	_, err = col.InsertOne(context.TODO(), doc)

	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Registered account " + doc.Email,
	}))
}

func AccountLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	type Req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type Res struct {
		Message string  `json:"message"`
		Payload *string `json:"payload"`
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		panic(err)
	}

	var req Req
	err = json.Unmarshal(body, &req)

	col := db.Collection("accounts")

	filter := bson.M{"email": req.Email}

	var doc models.AccountSchema
	err = col.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		switch err {
		case mongo.ErrNoDocuments:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write(duval(Res{
				Message: "Incorrect email or password!",
				Payload: nil,
			}))
			// http.Error(w, "Incorrect email or password!", http.StatusUnauthorized)

		default:
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(duval(Res{
				Message: InternalServerErrorMessage,
				Payload: nil,
			}))
		}
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(doc.Password), []byte(req.Password))

	if err != nil {
		switch err {
		case bcrypt.ErrMismatchedHashAndPassword:
			w.WriteHeader(http.StatusUnauthorized)
			w.Write(duval(Res{
				Message: "Incorrect email or password!",
				Payload: nil,
			}))

		default:
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(duval(Res{
				Message: InternalServerErrorMessage,
				Payload: nil,
			}))
		}
		return
	}

	_, _, kyou := time.Now().Date()
	_, _, docDate := doc.LastLogin.Date()

	if docDate < kyou {
		col = db.Collection("trackers")

		filter = bson.M{"owner": doc.Id}

		update := []bson.M{{"$set": bson.M{"remaining_sets": "$tracked_sets"}}}

		_, err := col.UpdateOne(context.TODO(), filter, update)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(duval(Res{
				Message: InternalServerErrorMessage,
				Payload: nil,
			}))
			return
		}
	}

	col = db.Collection("accounts")

	filter = bson.M{"email": req.Email}

	update := bson.M{"$set": bson.M{"last_login": time.Now()}}

	_, err = col.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: nil,
		}))
		return
	}

	type CustomClaims struct {
		Name string `json:"name"`
		jwt.RegisteredClaims
	}

	claims := CustomClaims{
		Name: doc.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(60 * time.Minute)),
			Issuer:    "探偵",
			Subject:   doc.Id.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)

	s, err := token.SignedString(authentication.PriKey)

	var goSecure bool

	if os.Getenv("DEV") == "dev" {
		goSecure = false
	} else {
		goSecure = true
	}

	cookie := http.Cookie{
		Name:     "token",
		Value:    s,
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   goSecure,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, &cookie)

	w.WriteHeader(200)
	_, err = w.Write(duval(Res{
		Message: doc.Name + " has logged in!",
		Payload: new(s),
	}))

	if err != nil {
		panic(err)
	}
}

func Verify(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Res struct {
		Message string
		Payload jwt.MapClaims
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Verified",
		Payload: claims,
	}))
}

func GetOwnedStudyset(w http.ResponseWriter, r *http.Request) {
	type Res struct {
		Message string                  `json:"message"`
		Payload []models.StudysetSchema `json:"payload,omitempty"`
	}

	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	col := db.Collection("studysets")

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: []models.StudysetSchema{},
		}))
		log.Println(err.Error())
		return
	}

	filter := bson.M{"owner": ownerOid}
	opts := options.Find().SetProjection(bson.M{"items": 0})

	cursor, err := col.Find(context.TODO(), filter, opts)

	var results []models.StudysetSchema

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: []models.StudysetSchema{},
		}))
		log.Println(err.Error())
		return
	}

	err = cursor.All(context.TODO(), &results)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: []models.StudysetSchema{},
		}))
		log.Println(err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Retrieved all studysets owned by" + claims["name"].(string),
		Payload: results,
	}))
}

func GetStudyset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type Res struct {
		Message string                 `json:"message"`
		Payload *models.StudysetSchema `json:"payload"`
	}

	studyset := r.PathValue("studyset")

	studysetOid, err := bson.ObjectIDFromHex(studyset)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: nil,
		}))
		log.Println(err.Error())
		return
	}

	col := db.Collection("studysets")

	var doc models.StudysetSchema

	filter := bson.M{"_id": studysetOid}

	err = col.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: nil,
		}))
		log.Println(err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Retrieved studyset " + doc.Name,
		Payload: new(doc),
	}))
}

func CreateStudyset(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	body, err := io.ReadAll(r.Body)

	type Res struct {
		Message string `json:"message"`
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	var doc models.StudysetSchema

	doc.Owner = ownerOid

	err = json.Unmarshal(body, &doc)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	col := db.Collection("studysets")

	_, err = col.InsertOne(context.TODO(), doc)

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Created new studyset!",
	}))
}

func UpdateStudyset(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Req struct {
		Id    string                   `json:"_id"`
		Name  string                   `json:"name"`
		Items []models.StudywordSchema `json:"items"`
	}

	type Res struct {
		Message string `json:"message"`
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	var req Req

	err = json.Unmarshal(body, &req)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	studysetOid, err := bson.ObjectIDFromHex(req.Id)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	col := db.Collection("studysets")

	filter := bson.M{"_id": studysetOid, "owner": ownerOid}
	update := bson.M{"$set": bson.M{"items": req.Items, "name": req.Name}}

	_, err = col.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Updated studyset",
	}))
}

func DeleteStudyset(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	type Res struct {
		Message string `json:"message"`
	}

	claims := r.Context().Value("claims").(jwt.MapClaims)
	studyset := r.PathValue("studyset")

	studysetOid, err := bson.ObjectIDFromHex(studyset)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	col := db.Collection("studysets")

	filter := bson.M{"_id": studysetOid, "owner": ownerOid}

	_, err = col.DeleteOne(context.TODO(), filter)

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Deleted studyset!",
	}))
}

func CreateTracker(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Res struct {
		Message string `json:"message"`
	}

	body, err := io.ReadAll(r.Body)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	var doc models.TrackerSchema

	doc.Owner = ownerOid
	doc.UpdatedAt = new(time.Now())

	err = json.Unmarshal(body, &doc)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		log.Println(err.Error())
		return
	}

	col := db.Collection("trackers")

	_, err = col.InsertOne(context.TODO(), doc)

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Created new tracker for " + claims["name"].(string),
	}))
}

func UpdateTracker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Req struct {
		TrackedSets []bson.ObjectID `json:"tracked_sets"`
	}

	type Res struct {
		Message string `json:"message"`
	}

	var req Req

	err := camino(r.Body, &req)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	col := db.Collection("trackers")

	var ownerOid bson.ObjectID

	deSanta(claims["sub"].(string), &ownerOid)

	filter := bson.M{"owner": ownerOid}
	update := bson.M{"$set": bson.M{"tracked_sets": req.TrackedSets}}

	_, err = col.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Updated tracker for " + claims["name"].(string),
	}))
}

func RemoveTrackerItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Req struct {
		SetId bson.ObjectID `json:"set_id"`
	}

	type Res struct {
		Message string `json:"message"`
	}

	var req Req

	err := camino(r.Body, &req)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	col := db.Collection("trackers")

	var ownerOid bson.ObjectID

	deSanta(claims["sub"].(string), &ownerOid)

	filter := bson.M{"owner": ownerOid}
	update := bson.M{"$pull": bson.M{"remaining_sets": req.SetId}}
	_, err = col.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Set " + req.SetId.Hex() + " cleared!",
	}))
}

func ResetTracker(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Res struct {
		Message string `json:"message"`
	}

	col := db.Collection("trackers")

	var ownerOid bson.ObjectID

	err := deSanta(claims["sub"].(string), &ownerOid)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	filter := bson.M{"owner": ownerOid}

	var doc models.TrackerSchema

	err = col.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	err = deSanta(claims["sub"].(string), &ownerOid)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	update := bson.M{"$set": bson.M{"remaining_sets": doc.TrackedSets}}

	_, err = col.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
		}))
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Reset tracker for " + claims["name"].(string),
	}))
}

func GetTracker(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")

	claims := r.Context().Value("claims").(jwt.MapClaims)

	type Res struct {
		Message string                `json:"message"`
		Payload *models.TrackerSchema `json:"payload"`
	}

	var ownerOid bson.ObjectID

	err := deSanta(claims["sub"].(string), &ownerOid)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(duval(Res{
			Message: InternalServerErrorMessage,
			Payload: nil,
		}))
		panic(err)
	}

	col := db.Collection("trackers")

	filter := bson.M{"owner": ownerOid}

	var doc models.TrackerSchema

	err = col.FindOne(context.TODO(), filter).Decode(&doc)

	w.WriteHeader(http.StatusOK)
	w.Write(duval(Res{
		Message: "Retrieved tracker for " + claims["name"].(string),
		Payload: new(doc),
	}))

}
