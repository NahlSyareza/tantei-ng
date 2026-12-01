package controllers

import (
	"context"
	"net/http"
	"tantei-ng/jsonwebtoken"
	"tantei-ng/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func RegisterAccount(c *gin.Context) {
	var collection *mongo.Collection = models.AccountCollection()

	type Req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	var req Req

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request. Please check your inputs!",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)

	if err != nil {
		panic(err)
	}

	doc := models.AccountSchema{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	collection.InsertOne(context.TODO(), doc)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Successfully registered new account",
	})
}

func LoginAccount(c *gin.Context) {
	type Req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req Req

	var err = c.BindJSON(&req)

	if err != nil {
		panic(err)
	}

	var doc models.AccountSchema

	var collection = models.AccountCollection()

	var filter = bson.M{"email": req.Email}

	err = collection.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		switch err {
		case mongo.ErrNoDocuments:
			c.JSON(http.StatusOK, gin.H{
				"message": "Invalid email or password",
			})
			return

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Internal server error",
			})
			return
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(doc.Password), []byte(req.Password))

	if err != nil {
		switch err {
		case bcrypt.ErrMismatchedHashAndPassword:
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid email or password",
			})
			return

		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Internal server error",
			})
			return
		}
	}

	type CustomClaims struct {
		Name string `json:"name"`
		jwt.RegisteredClaims
	}

	claims := CustomClaims{
		doc.Name,
		jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * time.Minute)),
			Issuer:    "江戸川コナン",
			Subject:   doc.Id.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)

	s, err := token.SignedString(jsonwebtoken.PriKey)

	// c.SetSameSite(http.SameSiteStrictMode)
	c.SetSameSite(http.SameSiteNoneMode)
	c.SetCookie("token", s, 1800, "/", "", true, true)

	var setIds []bson.ObjectID
	GetTrackedSetsAndReset(&setIds, doc.Id)

	c.IndentedJSON(http.StatusOK, gin.H{
		"message": "Login success!!",
		"token":   s,
	})
}

func VerifyAccount(c *gin.Context) {
	claims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Token doesn't exist",
			"payload": claims.(jwt.MapClaims),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Verified JWT Token",
		"payload": claims.(jwt.MapClaims),
	})
}

// Integrated into the login func already
// func OwnedSetsByAccount(c* gin.Context){
// Plan to be deprecated
func OwnedSetsAccountDEP(oid_par string) {
	// Try retrieve ALL created sets from an owner
	// oid is the owner's ObjectID
	// oid, err := bson.ObjectIDFromHex(c.Param("oid"))
	oid, err := bson.ObjectIDFromHex(oid_par)

	if err != nil {
		panic(err)
	}

	filter := bson.M{"owner": oid}
	opts := options.Find().SetProjection(bson.M{
		"_id":   1,
		"owner": 1,
	})

	collection := models.StudysetCollection()

	cursor, err := collection.Find(context.TODO(), filter, opts)

	if err != nil {
		panic(err)
	}

	var results []models.StudysetSchema

	err = cursor.All(context.TODO(), &results)

	if err != nil {
		panic(err)
	}

	if len(results) == 0 {
		// c.JSON(http.StatusOK, gin.H{"message": "This account either doesn't exist or doesn't have any sets owned"})
		return
	}

	var setIds []bson.ObjectID

	for _, v := range results {
		setIds = append(setIds, v.Id)
	}

	// Check for tracker
	trackerCollection := models.TrackerCollection()
	var trackerDoc models.TrackerSchema

	filter = bson.M{"owner": oid}
	err = trackerCollection.FindOne(context.TODO(), filter).Decode(&trackerDoc)

	if err != nil {
		switch err {
		case mongo.ErrNoDocuments:
			ima := time.Now()
			trackerCollection.InsertOne(context.TODO(), models.TrackerSchema{
				Owner:         oid,
				UpdatedAt:     &ima,
				RemainingSets: setIds,
			})

		default:
			break
		}
	}

	// if errors.Is(err, mongo.ErrNoDocuments) {
	// 	trackerCollection.InsertOne(context.TODO(), models.TrackerSchema{
	// 		Owner:         oid,
	// 		LastTime:      time.Now(),
	// 		RemainingSets: setIds,
	// 	})

	// } else {
	// }

}
