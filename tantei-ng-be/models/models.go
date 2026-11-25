package models

import (
	"fmt"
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

type StudywordSchema struct {
	Kanji    string `bson:"kanji" json:"kanji"`
	Furigana string `bson:"furigana" json:"furigana"`
	Latin    string `bson:"latin" json:"latin"`
	English  string `bson:"english" json:"english"`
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

type TrackerRefreshType string

const (
	Daily  TrackerRefreshType = "Daily"
	Weekly TrackerRefreshType = "Weekly"
)

type TrackedSets struct {
	Id   bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name string        `bson:"name,omitempty" json:"name,omitempty"`
}

type TrackerSchema struct {
	Id            bson.ObjectID      `bson:"_id,omitempty" json:"_id,omitempty"`
	Owner         bson.ObjectID      `bson:"owner" json:"owner"`
	RemainingSets []bson.ObjectID    `bson:"remaining_sets,omitempty" json:"remaining_sets,omitempty"`
	LastTime      time.Time          `bson:"last_time,omitempty" json:"last_time,omitempty"`
	RefreshType   TrackerRefreshType `bson:"refresh_type" json:"refresh_type"`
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
