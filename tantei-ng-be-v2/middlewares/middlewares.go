package middlewares

import (
	"context"
	"log"
	"net/http"
	"strings"
	"tantei-ng-be-v2/authentication"
	"tantei-ng-be-v2/controllers"

	"github.com/golang-jwt/jwt/v5"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizationHeader := r.Header.Get("Authorization")

		log.Println("Authorization header: " + authorizationHeader)

		next.ServeHTTP(w, r)
	})
}

func AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizationHeader := r.Header.Get("Authorization")
		authorizationHeader = strings.TrimPrefix(authorizationHeader, "Bearer ")

		token, err := jwt.Parse(authorizationHeader, func(t *jwt.Token) (any, error) {
			return &authentication.PriKey.PublicKey, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}))

		if err != nil {
			http.Error(w, controllers.UnauthorizedMessage, 401)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			http.Error(w, controllers.InternalServerErrorMessage, 500)
		}

		ctx := context.WithValue(r.Context(), "claims", claims)

		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
