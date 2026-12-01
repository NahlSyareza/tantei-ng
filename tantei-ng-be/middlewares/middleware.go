package middlewares

import (
	"log"
	"net/http"
	"strings"
	"tantei-ng/jsonwebtoken"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthenticateJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawHeader := c.GetHeader("Authorization")

		authHeader := strings.TrimPrefix(rawHeader, "Bearer ")

		token, err := jwt.Parse(authHeader, func(t *jwt.Token) (any, error) {
			return &jsonwebtoken.PriKey.PublicKey, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}))

		log.Println("Auth header: " + authHeader)

		if err != nil {
			log.Println("Actual error" + err.Error())
			c.JSON(http.StatusUnauthorized, gin.H{
				"msg": "Unauthorized token",
			})
			c.Abort()
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("claims", claims)

			c.Next()
		}
	}

}
