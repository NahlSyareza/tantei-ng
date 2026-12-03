package models

import (
	"fmt"
	"log"
	"tantei-ng/db"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type JWTSchema struct {
	Exp  int    `json:"exp"`
	Iat  int    `json:"iat"`
	Iss  string `json:"iss"`
	Name string `json:"name"`
	Sub  string `json:"sub"`
}

// type StudywordSchemaNG struct {
// 	Kanji        string   `bson:"kanji" json:"kanji"`
// 	Furigana     string   `bson:"furigana" json:"furigana"`
// 	Latin        string   `bson:"latin" json:"latin"`
// 	Translations []string `bson:"translations" json:"translations"`
// }

// type StudysetSchemaNG struct {
// 	Id    bson.ObjectID       `bson:"_id,omitempty" json:"_id,omitempty"`
// 	Owner bson.ObjectID       `bson:"owner" json:"owner"`
// 	Name  string              `bson:"name" json:"name"`
// 	Items []StudywordSchemaNG `bson:"items,omitempty" json:"items,omitempty"`
// }

type StudywordSchema struct {
	Kanji        string   `bson:"kanji" json:"kanji"`
	Furigana     string   `bson:"furigana" json:"furigana"`
	Latin        string   `bson:"latin" json:"latin"`
	Translations []string `bson:"translations" json:"translations"`
}

type StudysetSchema struct {
	Id    bson.ObjectID     `bson:"_id,omitempty" json:"_id,omitempty"`
	Owner bson.ObjectID     `bson:"owner" json:"owner"`
	Name  string            `bson:"name" json:"name"`
	Items []StudywordSchema `bson:"items,omitempty" json:"items,omitempty"`
}

type AccountSchema struct {
	Id       bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name     string        `bson:"name" json:"name"`
	Email    string        `bson:"email" json:"email"`
	Password string        `bson:"password" json:"password"`
}

type TrackerSchema struct {
	Id            bson.ObjectID   `bson:"_id,omitempty" json:"_id,omitempty"`
	Owner         bson.ObjectID   `bson:"owner" json:"owner"`
	RemainingSets []bson.ObjectID `bson:"remaining_sets" json:"remaining_sets"`
	TrackedSets   []bson.ObjectID `bson:"tracked_sets" json:"tracked_sets"`
	UpdatedAt     *time.Time      `bson:"updated_at" json:"updated_at"`
	RefreshType   string          `bson:"refresh_type" json:"refresh_type"`
}

func StudysetCollection() *mongo.Collection {
	if db.Client == nil {
		fmt.Printf("Database client error!")
		return nil
	}

	collection := db.Client.Database("tantei").Collection("studysets")

	return collection
}

func AccountCollection() *mongo.Collection {
	if db.Client == nil {
		fmt.Printf("Database client error!")
		return nil
	}

	collection := db.Client.Database("tantei").Collection("accounts")

	return collection
}

func TrackerCollection() *mongo.Collection {
	if db.Client == nil {
		fmt.Printf("Database client error!")
		return nil
	}

	collection := db.Client.Database("tantei").Collection("trackers")

	return collection
}

func GetCollection(collectionName string) *mongo.Collection {
	if db.Client == nil {
		log.Println("Database client error!")
		return nil
	}

	return db.Client.Database("tantei").Collection(collectionName)
}
