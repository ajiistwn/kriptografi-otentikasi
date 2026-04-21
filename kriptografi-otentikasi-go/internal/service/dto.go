package service

import (
	"github.com/google/uuid"
)

type dataTokenRegisterUser struct {
	Email string
	OTP   string
}

type dataTokenLoginUser struct {
	ID  uuid.UUID
	OTP string
}
