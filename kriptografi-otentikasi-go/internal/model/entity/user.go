package entity

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Nama      string    `gorm:"type:varchar(255);not null;column:nama"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;column:email"` // Tambahkan uniqueIndex
	Password  string    `gorm:"type:varchar(255);not null;column:password"`
	CreatedAt time.Time `gorm:"type:timestamp;default:current_timestamp;column:created_at"`
	UpdatedAt time.Time `gorm:"type:timestamp;default:current_timestamp;column:updated_at"`
}

// TableName override
func (User) TableName() string {
	return "users"
}
