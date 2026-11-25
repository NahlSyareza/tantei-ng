package controllers

import (
	"context"
	"fmt"
	"net/http"
	"tantei-ng/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func GetOwnedSetsAndSave(setIds *[]bson.ObjectID, _id bson.ObjectID) {
	filter := bson.M{"owner": _id}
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

	cursor.All(context.TODO(), &results)

	for _, v := range results {
		*setIds = append(*setIds, v.Id)

		// fmt.Printf("%d %s\n", i, v)
	}

}

func RefreshCheckTracker(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	ownerObjectId, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	filter := bson.D{{"owner", ownerObjectId}}

	collection := models.TrackerCollection()

	var doc models.TrackerSchema
	err = collection.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		panic(err)
	}

	currentTime := time.Now()

	elapsedTime := currentTime.Sub(doc.LastTime)

	if elapsedTime >= 24*time.Hour && doc.RefreshType == "Daily" {
		fmt.Printf("Daily reset triggered, blyat")
		var setIds []bson.ObjectID
		GetOwnedSetsAndSave(&setIds, ownerObjectId)

		collection := models.TrackerCollection()

		filter := bson.M{"owner": ownerObjectId}
		update := bson.D{{"$set", bson.D{{"remaining_sets", setIds}, {"last_time", time.Now()}}}}

		_, err = collection.UpdateOne(context.TODO(), filter, update)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, gin.H{
			"refresh_status": "Daily",
			"msg":            "Refreshed tracker since it has been one day or more",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "Nothing to see here, blyat",
	})
}

func GetTracker(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	owner, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	collection := models.TrackerCollection()

	filter := bson.M{"owner": owner}

	var result models.TrackerSchema

	err = collection.FindOne(context.TODO(), filter).Decode(&result)

	c.JSON(http.StatusOK, gin.H{
		"message": "Retrieved tracker for " + claims["name"].(string),
		"payload": result,
	})
}

type trackerHelper struct {
	SetId   string `json:"set_id,omitempty"`
	OwnerId string `json:"owner_id,omitempty"`
}

func RemoveItemTracker(c *gin.Context) {
	var helperDoc trackerHelper

	c.BindJSON(&helperDoc)

	setId, err := bson.ObjectIDFromHex(helperDoc.SetId)
	if err != nil {
		panic(err)
	}

	ownerId, err := bson.ObjectIDFromHex(helperDoc.OwnerId)
	if err != nil {
		panic(err)
	}

	collection := models.TrackerCollection()

	filter := bson.M{"owner": ownerId}
	update := bson.M{"$pull": bson.M{"remaining_sets": setId}}
	result, err := collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"msg": "Item not found dawg"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Removed item dawg"})
}

func ResetTracker(c *gin.Context) {
	// _id, err := bson.ObjectIDFromHex(c.Param("param1"))

	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	ownerObjectId, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	var setIds []bson.ObjectID

	GetOwnedSetsAndSave(&setIds, ownerObjectId)

	collection := models.TrackerCollection()

	filter := bson.M{"owner": ownerObjectId}
	update := bson.D{{"$set", bson.D{{"remaining_sets", setIds}}}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "Tracker reset for " + claims["name"].(string) + " (" + ownerObjectId.Hex() + ")",
		// "result":  result,
	})
}
