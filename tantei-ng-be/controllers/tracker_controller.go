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
)

func GetTrackedSetsAndReset(setIds *[]bson.ObjectID, ownerOid bson.ObjectID) {
	filter := bson.M{"owner": ownerOid}

	collection := models.GetCollection("trackers")

	var doc models.TrackerSchema

	err := collection.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		panic(err)
	}

	currentTime := time.Now()

	elapsedTime := currentTime.Sub(*doc.UpdatedAt)

	if (elapsedTime >= 24*time.Hour && doc.RefreshType == "Daily") || (elapsedTime >= 7*24*time.Hour && doc.RefreshType == "Weekly") {
		for _, v := range doc.TrackedSets {
			*setIds = append(*setIds, v)
		}
	}

}

func RefreshCheckTracker(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Server missing required values!",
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

	elapsedTime := currentTime.Sub(*doc.UpdatedAt)

	if elapsedTime >= 24*time.Hour && doc.RefreshType == "Daily" {
		fmt.Printf("Daily reset triggered, blyat")
		var setIds []bson.ObjectID
		GetTrackedSetsAndReset(&setIds, ownerObjectId)

		collection := models.TrackerCollection()

		filter := bson.M{"owner": ownerObjectId}
		update := bson.D{{"$set", bson.D{{"remaining_sets", setIds}, {"last_time", time.Now()}}}}

		_, err = collection.UpdateOne(context.TODO(), filter, update)

		if err != nil {
			panic(err)
		}

		c.JSON(http.StatusOK, gin.H{
			"refresh_status": "Daily",
			"message":        "Refreshed tracker since it has been one day or more",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Nothing to see here, blyat",
	})
}

func GetTracker(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Server missing required values!",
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

func CreateTracker(c *gin.Context) {
	rawClaims, exist := c.Get("claims")

	if !exist {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error!",
		})
	}

	claims := rawClaims.(jwt.MapClaims)

	collection := models.GetCollection("trackers")

	oid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	type Req struct {
		RefreshType   string          `json:"refresh_type"`
		RemainingSets []bson.ObjectID `json:"remaining_sets"`
		TrackedSets   []bson.ObjectID `json:"tracked_sets"`
	}

	var req Req

	if err = c.ShouldBindJSON(&req); err != nil {
		panic(err)
	}

	imagawa := time.Now()

	doc := models.TrackerSchema{
		Owner:         oid,
		UpdatedAt:     &imagawa,
		TrackedSets:   req.TrackedSets,
		RemainingSets: req.RemainingSets,
		RefreshType:   req.RefreshType,
	}

	collection.InsertOne(context.TODO(), doc)

	c.JSON(http.StatusOK, gin.H{
		"message": "Created new tracker",
	})
}

func UpdateTracker(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": unauedMessage,
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	type Req struct {
		TrackedSets []bson.ObjectID `json:"tracked_sets"`
	}

	var req Req

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": iseMessage,
		})
		return
	}

	collection := models.GetCollection("trackers")

	ownerOid, err := bson.ObjectIDFromHex(claims["sub"].(string))

	filter := bson.M{
		"owner": ownerOid,
	}
	update := bson.M{"$set": bson.M{"tracked_sets": req.TrackedSets}}

	result, err := collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "No match found bro",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Updated tracker for owner " + claims["name"].(string),
	})
}

func RemoveItemTracker(c *gin.Context) {
	type Req struct {
		SetId   string `json:"set_id"`
		OwnerId string `json:"owner_id"`
	}

	var req Req

	if err := c.ShouldBindJSON(&req); err != nil {
		panic(err)
	}

	// var helperDoc trackerHelper

	// c.BindJSON(&helperDoc)

	setId, err := bson.ObjectIDFromHex(req.SetId)
	if err != nil {
		panic(err)
	}

	ownerId, err := bson.ObjectIDFromHex(req.OwnerId)
	if err != nil {
		panic(err)
	}

	collection := models.TrackerCollection()

	filter := bson.M{"owner": ownerId}
	update := bson.M{"$pull": bson.M{"remaining_sets": setId}, "$set": bson.M{}}
	result, err := collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Item not found dawg"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Removed item dawg"})
}

func ResetTracker(c *gin.Context) {
	// _id, err := bson.ObjectIDFromHex(c.Param("param1"))

	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	ownerObjectId, err := bson.ObjectIDFromHex(claims["sub"].(string))

	if err != nil {
		panic(err)
	}

	var setIds []bson.ObjectID

	GetTrackedSetsAndReset(&setIds, ownerObjectId)

	collection := models.TrackerCollection()

	filter := bson.M{"owner": ownerObjectId}
	// update := bson.D{{"$set", bson.D{{"remaining_sets", setIds}}}}
	update := bson.M{"$set": bson.M{"remaining_sets": setIds}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tracker reset for " + claims["name"].(string) + " (" + ownerObjectId.Hex() + ")",
	})
}
