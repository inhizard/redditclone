package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"redditclone/internal/user"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
)

type UserRepository interface {
	Create(string, string) (*user.User, error)
	Find(string, string) (*user.User, error)
	FindByUsername(string) (*user.User, error)
}

type UserHandler struct {
	users  UserRepository
	secret []byte
}

func NewUserHandler(users UserRepository, secret string) *UserHandler {
	return &UserHandler{users: users, secret: []byte(secret)}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var form *user.Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		http.Error(w, `"message": "bad request"`, http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, `"message": "bad request"`, http.StatusBadRequest)
		return
	}

	validUsername, _ := regexp.MatchString("^[a-zA-Z0-9_-]{1,32}$", form.Username)
	if !validUsername {
		writeValidationError(w, "username", "must be 1-32 letters, digits, underscores or hyphens")
		return
	}
	if utf8.RuneCountInString(form.Password) < 8 || len(form.Password) > 72 {
		writeValidationError(w, "password", "must be at least 8 characters and at most 72 bytes")
		return
	}

	u, err := h.users.Create(form.Username, form.Password)
	if errors.Is(err, user.ErrUsernameTaken) {
		writeValidationError(w, "username", "already exists")
		return
	}
	if err != nil {
		http.Error(w, `"message": "internal server error"`, http.StatusInternalServerError)
		return
	}

	now := time.Now()
	claims := user.Claims{
		User:      u,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(h.secret)
	if err != nil {
		http.Error(w, `"message": "internal server error"`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var form *user.Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		http.Error(w, `"message": "bad request"`, http.StatusBadRequest)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, `"message": "bad request"`, http.StatusBadRequest)
		return
	}

	u, err := h.users.Find(form.Username, form.Password)
	if errors.Is(err, user.ErrUserNotFound) {
		http.Error(w, `"message": "user not found"`, http.StatusUnauthorized)
		return
	}
	if errors.Is(err, user.ErrInvalidPassword) {
		http.Error(w, `"message": "invalid password"`, http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, `"message": "internal server error"`, http.StatusInternalServerError)
		return
	}

	now := time.Now()
	claims := user.Claims{
		User:      u,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(h.secret)
	if err != nil {
		http.Error(w, `"message": "internal server error"`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}

func writeValidationError(w http.ResponseWriter, param, message string) {
	http.Error(
		w,
		fmt.Sprintf(`{"location": "body", "param": "%s", "msg": "%s"}`, param, message),
		http.StatusUnprocessableEntity,
	)
}
