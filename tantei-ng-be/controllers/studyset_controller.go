package controllers

import (
	"context"
	"fmt"
	"net/http"
	"tantei-ng/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func GetOwnedStudyset(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	var ownerObjectId, err = bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	var collection *mongo.Collection = models.StudysetCollection()

	var opts = options.Find().SetProjection(bson.D{{"items", 0}})
	filter := bson.D{{"owner", ownerObjectId}}
	cursor, err := collection.Find(context.TODO(), filter, opts)

	var results []models.StudysetSchema

	err = cursor.All(context.TODO(), &results)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Retrieved stuysets for " + ownerObjectId.String(),
		"payload": results,
	})
}

func ReadStudyset(c *gin.Context) {
	var collection *mongo.Collection = models.StudysetCollection()
	var studysetParam = c.Param("studyset")

	setObjectId, err := bson.ObjectIDFromHex(studysetParam)

	if err != nil {
		panic(err)
	}

	filter := bson.D{{"_id", setObjectId}}

	var result models.StudysetSchema
	err = collection.FindOne(context.TODO(), filter).Decode(&result)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Retrieved studyset of _id: " + setObjectId.String(),
		"payload": result,
	})
}

func CreateStudyset(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Token missing",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	collection := models.StudysetCollection()

	type Req struct {
		Name  string                   `json:"name"`
		Items []models.StudywordSchema `json:"items,omitempty"`
	}

	var req Req

	err := c.BindJSON(&req)

	ownerObjectId, err := bson.ObjectIDFromHex(claims["sub"].(string))

	doc := models.StudysetSchema{
		Id:    bson.NewObjectID(),
		Owner: ownerObjectId,
		Name:  req.Name,
		Items: req.Items,
	}

	if err != nil {
		panic(err)
	}

	collection.InsertOne(context.TODO(), doc)

	c.IndentedJSON(http.StatusCreated, gin.H{
		"msg": "Created new set!",
	})
}

// Change the collectionOid from params to pure plain Req body shit
func UpdateStudyset(c *gin.Context) {
	collection := models.StudysetCollection()

	type Req struct {
		Name  string                   `json:"name"`
		Items []models.StudywordSchema `json:"items"`
	}

	var req Req

	c.BindJSON(&req)

	collectionId, err := bson.ObjectIDFromHex(c.Param("studyset"))

	if err != nil {
		panic(err)
	}

	fmt.Print(req.Items)

	filter := bson.M{"_id": collectionId}
	update := bson.M{"$set": bson.M{"items": req.Items}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)

	c.IndentedJSON(http.StatusOK, gin.H{"msg": "Studyset successfully edited"})
}

func DeleteStudyset(c *gin.Context) {
	studyset := c.Param("studyset")

	studysetOid, err := bson.ObjectIDFromHex(studyset)

	if err != nil {
		panic(err)
	}

	studysetCollection := models.StudysetCollection()

	filter := bson.D{{"_id", studysetOid}}

	_, err = studysetCollection.DeleteOne(context.TODO(), filter)

	c.IndentedJSON(http.StatusOK, gin.H{
		"msg": "Deleted studyset " + studyset,
	})
}
