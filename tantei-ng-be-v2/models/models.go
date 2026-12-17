package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TestInter struct {
	Text   string
	Number int
}

type JWTSchema struct {
	Exp  int    `json:"exp"`
	Iat  int    `json:"iat"`
	Iss  string `json:"iss"`
	Name string `json:"name"`
	Sub  string `json:"sub"`
}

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
	Items []StudywordSchema `bson:"items,omitempty" json:"items"`
}

type AccountSchema struct {
	Id        bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Name      string        `bson:"name" json:"name"`
	Email     string        `bson:"email" json:"email"`
	Password  string        `bson:"password" json:"password"`
	LastLogin *time.Time    `bson:"last_login,omitempty" json:"last_login,omitempty"`
}

type TrackerSchema struct {
	Id            bson.ObjectID   `bson:"_id,omitempty" json:"_id,omitempty"`
	Owner         bson.ObjectID   `bson:"owner" json:"owner"`
	RemainingSets []bson.ObjectID `bson:"remaining_sets" json:"remaining_sets"`
	TrackedSets   []bson.ObjectID `bson:"tracked_sets" json:"tracked_sets"`
	UpdatedAt     *time.Time      `bson:"updated_at" json:"updated_at"`
	RefreshType   string          `bson:"refresh_type" json:"refresh_type"`
}
