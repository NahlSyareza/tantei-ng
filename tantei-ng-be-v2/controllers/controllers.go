package controllers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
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

func Register(w http.ResponseWriter, r *http.Request) {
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

func Login(w http.ResponseWriter, r *http.Request) {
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

	cookie := http.Cookie{
		Name:     "token",
		Value:    "Bearer " + s,
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteNoneMode,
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
