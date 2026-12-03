package controllers

import (
	"context"
	"log"
	"net/http"
	"tantei-ng/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCtrller(c *gin.Context) {
	rawClaims, exists := c.Get("claims")

	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Server missing required values!",
		})
		return
	}

	claims := rawClaims.(jwt.MapClaims)

	c.JSON(http.StatusOK, gin.H{
		"msg":     "Success",
		"payload": claims,
	})
}

func Gullywax(c *gin.Context) {
	type Req struct {
		StudysetId string `json:"studyset_id"`
	}

	var req Req

	if err := c.ShouldBindJSON(&req); err != nil {
		panic(err)
	}

	studysetOid, err := bson.ObjectIDFromHex(req.StudysetId)

	if err != nil {
		panic(err)
	}

	collection := models.GetCollection("studysets")

	var doc models.StudysetSchema

	filter := bson.M{"_id": studysetOid}

	_ = collection.FindOne(context.TODO(), filter).Decode(&doc)

	type ProgenT20 struct {
		Kanji        string   `bson:"kanji" json:"kanji"`
		Furigana     string   `bson:"furigana" json:"furigana"`
		Latin        string   `bson:"latin" json:"latin"`
		Translations []string `bson:"translations" json:"translations"`
	}

	var replacement []ProgenT20

	for _, v := range doc.Items {
		var opressor ProgenT20

		opressor.Furigana = v.Furigana
		opressor.Kanji = v.Kanji
		opressor.Latin = v.Latin
		// opressor.Translations = []string{v.Translations}

		replacement = append(replacement, opressor)
	}

	update := bson.M{"$set": bson.M{"items": replacement}}

	_, err = collection.UpdateOne(context.TODO(), filter, update)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Transformed Studyset " + req.StudysetId,
	})
}

func EastOfAll(c *gin.Context) {
	collection := models.GetCollection("studysets")

	studyset := c.Param("studyset")

	log.Println(studyset)

	studysetOid, err := bson.ObjectIDFromHex(studyset)

	if err != nil {
		panic(err)
	}

	var doc models.StudysetSchema

	filter := bson.M{"_id": studysetOid}

	err = collection.FindOne(context.TODO(), filter).Decode(&doc)

	if err != nil {
		panic(err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "You aight white boy",
		"payload": doc,
	})
}
