package middleware

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequireAuth(c *gin.Context) {
	fmt.Println("In middleware")
	// define variables
	var tokenString string
	var err error

	// check if authorization header exists
	// if header exists, check for bearer token in the header
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		fmt.Println("auth token exists in header")
		parts := strings.SplitN(authHeader, " ", 2)
		if (len(parts)) == 2 && strings.ToLower(parts[0]) == "bearer" {
			tokenString = parts[1]
		}
	}

	// if the authorization header token is empty, check for the token in cookie
	if tokenString == "" {
		fmt.Println("auth token exists in cookie")
		tokenString, err = c.Cookie("Authorization")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization token cookie missing",
			})
			return
		}
		fmt.Printf("token in cookie: %s\n", tokenString)
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(os.Getenv("SIGN_SECRET")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		log.Fatal(err)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": err,
		})
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		// check for expiry
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Token expired",
			})
		}

		// find the user
		// var user models.User
		// config.DB.DB.First(&user, claims["sub"])

		// if user.ID == 0 {
		// 	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		// 		"error": "user not set in cookie token",
		// 	})
		// 	return
		// }
		// c.Set("user", user)

		c.Next()
	} else {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"error": "Claims do not match",
		})
		return
	}
}
