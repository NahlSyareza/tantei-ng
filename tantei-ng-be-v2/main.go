package main

import (
	"log"
	"net/http"
	"os"
	"tantei-ng-be-v2/authentication"
	"tantei-ng-be-v2/db"
	"tantei-ng-be-v2/middlewares"
	"tantei-ng-be-v2/routes"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Godotenv failed to load!")
	}

	db.DB()
	authentication.TwoPair()

	mux := http.NewServeMux()

	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("真実はいつも一つ"))

		if err != nil {
			panic(err)
		}
	})

	routes.Routes(mux)

	bind := ""

	if os.Getenv("DEV") == "dev" {
		bind = "127.0.0.1"
	}

	http.ListenAndServe(bind+":"+os.Getenv("PORT"), middlewares.CorsMiddleware(mux))
}
