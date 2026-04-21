package repository

import (
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/model/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	ListUser(telepon, email, search string) ([]entity.User, error)
	CreateUser(user *entity.User) error
	DetailUser(id uuid.UUID) (*entity.User, error)
	UpdateUser(user *entity.User) error
	DeleteUser(id uuid.UUID) error

	FindByEmail(email string) (*entity.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepository) ListUser(telepon, email, search string) ([]entity.User, error) {
	var users []entity.User

	query := r.db.Model(&entity.User{})

	// Filter opsional berdasarkan telepon atau email
	if telepon != "" {
		query = query.Where("telepon ILIKE ?", "%"+telepon+"%")
	}
	if email != "" {
		query = query.Where("email ILIKE ?", "%"+email+"%")
	}

	if search != "" {
		query = query.Where("nama ILIKE ?", "%"+search+"%")
	}

	if err := query.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *userRepository) CreateUser(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) DetailUser(id uuid.UUID) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("id = ?", id).First(&user).Error
	return &user, err
}

func (r *userRepository) UpdateUser(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) DeleteUser(id uuid.UUID) error {
	return r.db.Delete(&entity.User{}, "id = ?", id).Error
}
