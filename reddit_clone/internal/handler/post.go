package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type PostRepository interface {
	List() []*post.Post
	GetByID(string) (*post.Post, error)
	GetByCategory(string) []*post.Post
	GetByUsername(string) []*post.Post
	Add(*post.Post) (*post.Post, error)
	AddComment(string, *post.Comment) (*post.Post, error)
	DeleteComment(string, string, string) (*post.Post, error)
	Delete(string, string) error
	Vote(string, string, int) (*post.Post, error)
}

type PostHandler struct {
	posts PostRepository
	users UserRepository
}

func NewPostHandler(posts PostRepository, users UserRepository) *PostHandler {
	return &PostHandler{posts: posts, users: users}
}

func (h *PostHandler) List(w http.ResponseWriter, _ *http.Request) {
	posts := h.posts.List()

	slices.SortFunc(posts, func(a *post.Post, b *post.Post) int {
		return b.Score - a.Score
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	post, err := h.posts.GetByID(r.PathValue("postId"))

	if err != nil {
		http.Error(w, `{"message": "post not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	posts := h.posts.GetByCategory(r.PathValue("category"))

	slices.SortFunc(posts, func(a *post.Post, b *post.Post) int {
		return b.Score - a.Score
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) Add(w http.ResponseWriter, r *http.Request) {
	var p post.Post
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, `{"error": "bad request"}`, http.StatusBadRequest)
		return
	}

	user, ok := middleware.GetUser(r.Context())
	if !ok {
		http.Error(w, `{"error": "auth error"}`, http.StatusInternalServerError)
		return
	}

	p.ID = uuid.NewString()
	p.Score = 0
	p.Author = &post.User{
		ID:       user.ID,
		Username: user.Username,
	}
	p.Created = time.Now()
	p.Votes = make([]*post.Vote, 0)
	p.Comments = make([]*post.Comment, 0)
	p.Vote(user.ID, 1)

	newPost, err := h.posts.Add(&p)
	if err != nil {
		http.Error(w, `{"error": "db error"}`, http.StatusInternalServerError)
		return
	}

	newPost.CalculateUpvotePercentage()

	resp, err := json.Marshal(newPost)
	if err != nil {
		http.Error(w, `{"error": "json marshal error"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(resp)
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Comment string `json:"comment"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "bad request")
		return
	}
	if strings.TrimSpace(req.Comment) == "" || utf8.RuneCountInString(req.Comment) > 2000 {
		writeValidationError(w, "comment", "must be 1-2000 characters long")
		return
	}

	currentUser, ok := middleware.GetUser(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	comment := &post.Comment{
		ID:      uuid.NewString(),
		Author:  &post.User{ID: currentUser.ID, Username: currentUser.Username},
		Body:    req.Comment,
		Created: time.Now(),
	}

	updated, err := h.posts.AddComment(r.PathValue("postId"), comment)
	if errors.Is(err, post.ErrPostNotFound) {
		writeJSONError(w, http.StatusNotFound, "post not found")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(updated)
}

func (h *PostHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := middleware.GetUser(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	updated, err := h.posts.DeleteComment(r.PathValue("postId"), r.PathValue("commentId"), currentUser.ID)
	switch {
	case errors.Is(err, post.ErrPostNotFound):
		writeJSONError(w, http.StatusNotFound, "post not found")
		return
	case errors.Is(err, post.ErrCommentNotFound):
		writeJSONError(w, http.StatusNotFound, "comment not found")
		return
	case errors.Is(err, post.ErrForbidden):
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := middleware.GetUser(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	err := h.posts.Delete(r.PathValue("postId"), currentUser.ID)
	switch {
	case errors.Is(err, post.ErrPostNotFound):
		writeJSONError(w, http.StatusNotFound, "post not found")
		return
	case errors.Is(err, post.ErrForbidden):
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "success"})
}

func (h *PostHandler) Upvote(w http.ResponseWriter, r *http.Request) {
	h.setVote(w, r, 1)
}

func (h *PostHandler) Downvote(w http.ResponseWriter, r *http.Request) {
	h.setVote(w, r, -1)
}

func (h *PostHandler) Unvote(w http.ResponseWriter, r *http.Request) {
	h.setVote(w, r, 0)
}

func (h *PostHandler) setVote(w http.ResponseWriter, r *http.Request, vote int) {
	currentUser, ok := middleware.GetUser(r.Context())
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	updated, err := h.posts.Vote(r.PathValue("postId"), currentUser.ID, vote)
	switch {
	case errors.Is(err, post.ErrPostNotFound):
		writeJSONError(w, http.StatusNotFound, "post not found")
		return
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

func (h *PostHandler) GetByUsername(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	_, err := h.users.FindByUsername(username)
	if errors.Is(err, user.ErrUserNotFound) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"message": "user not found"})
		return
	}
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": "internal server error"})
		return
	}

	posts := h.posts.GetByUsername(username)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"message": message})
}
