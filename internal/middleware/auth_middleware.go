package middleware

import (
	"SubscriptionTracker/internal/repository"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(authRepo repository.AuthRepository) gin.HandlerFunc{
	return func(c *gin.Context){
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer "){
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"Error": "Authorization header tidak valid"})
			return 
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		isBlacklisted, err := authRepo.IsTokenBlackListed(tokenString)

		if err != nil || isBlacklisted {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token sudah tidak berlaku, silakan login ulang"})
			return
		}

		secret := os.Getenv("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error){
			return []byte(secret), nil
		})

		if err != nil || !token.Valid{
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid atau kadaluarsa"})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("user_id", claims["user_id"])
		}

		c.Next()
	}
}