package db

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var client *mongo.Client

func DB() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Godotenv failed to load!")
	}

	var uri string = os.Getenv("MONGODB_URI")
	var docs string = "www.mongodb.com/docs/drivers/go/current/"
	if uri == "" {
		log.Fatal("Set your 'MONGODB_URI' environment variable. " +
			"See: " + docs +
			"usage-examples/#environment-variable")
	}

	client, err = mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		// Perhaps something better than panic is better
		panic(err)
	}

	log.Println("Connected to MongoDB!")
}

func Collection(collectionName string) *mongo.Collection {
	col := client.Database("tantei").Collection(collectionName)

	return col
}
