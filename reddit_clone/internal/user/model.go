package user

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrUsernameTaken = errors.New("username already exists")
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidPassword = errors.New("invalid password")
)


type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Claims struct {
	User *User `json:"user"`
	jwt.RegisteredClaims
}