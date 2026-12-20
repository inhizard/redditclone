package user

import (
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type account struct {
	user         *User
	passwordHash []byte
}

type Repository struct {
	mu    sync.RWMutex
	users map[string]*account
}

func NewRepository() *Repository {
	return &Repository{users: make(map[string]*account)}
}

func (r *Repository) Create(username, password string) (*User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return &User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := strings.ToLower(username)
	if _, exists := r.users[key]; exists {
		return &User{}, ErrUsernameTaken
	}

	u := &User{ID: strconv.Itoa(len(r.users) + 1), Username: username}
	r.users[key] = &account{user: u, passwordHash: hash}
	return u, nil
}

func (r *Repository) FindByUsername(username string) (*User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(username)
	account, exists := r.users[key]
	if !exists {
		return &User{}, ErrUserNotFound
	}
	return account.user, nil
}

func (r *Repository) Find(username, password string) (*User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(username)
	account, exists := r.users[key]
	if !exists {
		return &User{}, ErrUserNotFound
	}

	if bcrypt.CompareHashAndPassword(account.passwordHash, []byte(password)) != nil {
		return &User{}, ErrInvalidPassword
	}

	return account.user, nil
}
