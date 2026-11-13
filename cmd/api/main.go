package main

import (
	"SubscriptionTracker/internal/config"
	"fmt"
	"log"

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
	fmt.Println("Aplikasi berhasil berjalan dan database siap digunakan")
}