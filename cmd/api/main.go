package main

import (
	"SubscriptionTracker/internal/config"
	"SubscriptionTracker/internal/handler"
	"SubscriptionTracker/internal/middleware"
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

	txRepo := repository.NewTransactionRepository(db)
	txService := service.NewTransactionService(txRepo)
	txHandler := handler.NewTransactionHandler(txService)

	r := gin.Default()

	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/logout", authHandler.Logout)
	}

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(authRepo))
	{
		protected.POST("/categories", txHandler.CreateCategory)
		protected.GET("/categories", txHandler.GetCategories)
		protected.DELETE("/categories/:id", txHandler.DeleteCategory)

		protected.POST("/transactions", txHandler.CreateTransaction)
		protected.GET("/transactions", txHandler.GetTransactions)
		protected.GET("/transactions/:id", txHandler.GetTransactionByID)
		protected.PUT("/transactions/:id", txHandler.UpdateTransaction)
		protected.DELETE("/transactions/:id", txHandler.DeleteTransaction)

		protected.GET("/summary", txHandler.GetSummary)
	}

	log.Println("Server berjalan di http://localhost:8080")
	r.Run(":8080")
}