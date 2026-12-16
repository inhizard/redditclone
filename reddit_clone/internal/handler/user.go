package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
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
}

type UserHandler struct {
	users  UserRepository
	secret []byte
	logger *slog.Logger
}

func NewUserHandler(users UserRepository, secret string, logger *slog.Logger) *UserHandler {
	return &UserHandler{users: users, secret: []byte(secret), logger: logger}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var form *user.Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	validUsername, _ := regexp.MatchString("^[a-zA-Z0-9_-]{1,32}$", form.Username)
	if !validUsername {
		h.writeValidationError(w, "username", "must be 1-32 letters, digits, underscores or hyphens")
		return
	}
	if utf8.RuneCountInString(form.Password) < 8 || len(form.Password) > 72 {
		h.writeValidationError(w, "password", "must be at least 8 characters and at most 72 bytes")
		return
	}

	u, err := h.users.Create(form.Username, form.Password)
	if errors.Is(err, user.ErrUsernameTaken) {
		h.writeValidationError(w, "username", "already exists")
		return
	}
	if err != nil {
		h.logger.Error("Create user error", "error", err)
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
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
		h.logger.Error("Sign token error", "error", err)
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}
	h.writeJSON(w, http.StatusCreated, map[string]string{"token": tokenString})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var form *user.Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&form); err != nil || form == nil {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		h.writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	u, err := h.users.Find(form.Username, form.Password)
	if errors.Is(err, user.ErrUserNotFound) {
		h.writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "user not found"})
		return
	}
	if errors.Is(err, user.ErrInvalidPassword) {
		h.writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "invalid password"})
		return
	}
	if err != nil {
		h.logger.Error("Find user error", "error", err)
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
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
		h.logger.Error("Sign token error", "error", err)
		h.writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func (h *UserHandler) writeValidationError(w http.ResponseWriter, param, message string) {
	h.writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"errors": []map[string]string{{"location": "body", "param": param, "msg": message}},
	})
}

func (h *UserHandler) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.Error("Encode error", "error", err)
	}
}
