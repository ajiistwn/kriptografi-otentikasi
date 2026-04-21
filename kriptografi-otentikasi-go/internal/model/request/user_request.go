package request

import "github.com/google/uuid"

type CreateAdminRequest struct {
	Nama     string `json:"nama" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
	Email    string `json:"email" validate:"required,email"`
	Telepon  string `json:"telepon" validate:"omitempty"`
}

type UpdateAdminRequest struct {
	ID      uuid.UUID `json:"id" validate:"required,uuid"`
	Nama    string    `json:"nama" validate:"required"`
	Email   string    `json:"email" validate:"required,email"`
	Telepon string    `json:"telepon" validate:"omitempty"`
}

type ListAdminRequest struct {
	Page  int `query:"page" validate:"min=1"`
	Limit int `query:"limit" validate:"min=1,max=100"`
}
