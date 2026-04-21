package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/ajiistwn/kriptografi-otentikasi-go/database"
	"github.com/ajiistwn/kriptografi-otentikasi-go/database/migrations"
)

func main() {
	_ = godotenv.Load()

	db := database.ConnectDatabase()
	migrations.Run(db)

	log.Println("🚀 migration finished")
}
