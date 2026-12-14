package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"redditclone/internal/post"
	"slices"
)

type PostRepository interface {
	List() []*post.Post
	GetByID(string) (*post.Post, error)
	GetByCategory(string) []*post.Post
}

type PostHandler struct {
	posts  PostRepository
	logger *slog.Logger
}

func NewPostHandler(posts PostRepository, logger *slog.Logger) *PostHandler {
	return &PostHandler{posts: posts, logger: logger}
}

func (h *PostHandler) List(w http.ResponseWriter, _ *http.Request) {
	posts := h.posts.List()

	slices.SortFunc(posts, func(a *post.Post, b *post.Post) int {
		return b.Score - a.Score
	})

	h.writeJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	post, err := h.posts.GetByID(r.PathValue("postId"))

	if err != nil {
		h.writeJSON(w, http.StatusNotFound, map[string]string{"message": err.Error()})
		return
	}

	h.writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	posts := h.posts.GetByCategory(r.PathValue("category"))

	slices.SortFunc(posts, func(a *post.Post, b *post.Post) int {
		return b.Score - a.Score
	})

	h.writeJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.Error("Encode error", "error", err)
	}
}
