package main

import (
	"SubscriptionTracker/internal/config"
	"SubscriptionTracker/internal/handler"
	"SubscriptionTracker/internal/repository"
	"SubscriptionTracker/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main(){
	err := godotenv.Load()
	if err != nil {
		log.Println("File env tidak ditemukan")
	}

	db := config.ConnectDB()
	if db == nil {
		log.Fatal("database tidak ditemukan")
	}

	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepo)
	authHandler := handler.NewAuthHandler(authService)

	r := gin.Default()

	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/logout", authHandler.Logout)
	}

	log.Println("Server berjalan di http://localhost:8080")
	r.Run(":8080")
}