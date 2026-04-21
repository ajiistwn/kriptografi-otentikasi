package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/ajiistwn/kriptografi-otentikasi-go/config"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	dbConfig := config.LoadDatabaseConfig()

	db, err := gorm.Open(postgres.Open(dbConfig.Dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ database connection failed:", err)
	}

	DB = db
	log.Println("✅ database connected")

	return db
}
