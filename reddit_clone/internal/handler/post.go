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

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		h.logger.Error("Encoding error", "error", err)
	}
}
