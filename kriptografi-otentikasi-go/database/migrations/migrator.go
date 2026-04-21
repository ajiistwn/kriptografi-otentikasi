package migrations

import (
	"log"

	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/model/entity"
	"gorm.io/gorm"
)

func Run(db *gorm.DB) {
	err := db.AutoMigrate(
		&entity.User{},
	)
	if err != nil {
		log.Fatal("❌ migration failed:", err)
	}

	log.Println("✅ all migrations completed")
}
