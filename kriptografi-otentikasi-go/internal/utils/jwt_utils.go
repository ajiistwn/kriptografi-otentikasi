package utils

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTutil interface untuk operasi JWT hanya untuk admin
type JWTutil interface {
	GenerateToken(id uuid.UUID, email string, duration time.Duration) (string, error)
	VerifyToken(tokenString string) (*JWTClaims, error)
}

// JWTClaims adalah custom claims untuk JWT admin
type JWTClaims struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	jwt.RegisteredClaims
}

// JWTUtil adalah struct untuk implementasi JWT
type JWTUtil struct {
	secretKey string
}

// NewJWTUtil membuat instance baru JWTUtil
func NewJWTUtil(secret string) *JWTUtil {
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
		if secret == "" {
			panic("JWT_SECRET is not set in environment variables")
		}
	}
	return &JWTUtil{secretKey: secret}
}

// GenerateTokenAdmin membuat JWT token baru untuk admin
func (j *JWTUtil) GenerateToken(id uuid.UUID, email string, duration time.Duration) (string, error) {
	claims := &JWTClaims{
		ID:    id,
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(j.secretKey))
	if err != nil {
		return "", fmt.Errorf("error signing token: %w", err)
	}

	return signedToken, nil
}

// VerifyTokenAdmin memverifikasi JWT token dan mengembalikan claims admin
func (j *JWTUtil) VerifyToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(j.secretKey), nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("error parsing token: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, errors.New("invalid claims type")
	}

	if claims.Email == "" {
		return nil, errors.New("email not found in token")
	}

	return claims, nil
}
