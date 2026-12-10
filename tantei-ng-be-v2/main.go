package main

import (
	"net/http"
	"tantei-ng-be-v2/authentication"
	"tantei-ng-be-v2/db"
	"tantei-ng-be-v2/middlewares"
	"tantei-ng-be-v2/routes"
)

func main() {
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

	http.ListenAndServe("127.0.0.1:28080", middlewares.CorsMiddleware(mux))
}