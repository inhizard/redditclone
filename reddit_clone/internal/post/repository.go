package post

import (
	"sync"
	"time"
)

type Repository struct {
	mu    sync.RWMutex
	posts []*Post
}

func NewRepository() *Repository {
	return &Repository{
		posts: []*Post{
			{
				ID:               "507f1f77bcf86cd799439012",
				Title:            "The Go programming language",
				Type:             "link",
				URL:              "https://go.dev/",
				Category:         "programming",
				Author:           &User{ID: "507f1f77bcf86cd799439011", Username: "alice"},
				Created:          time.Date(2026, time.November, 2, 10, 0, 0, 0, time.UTC),
				Score:            1,
				Votes:            []*Vote{{User: "507f1f77bcf86cd799439011"}},
				Comments:         []*Comment{},
				UpvotePercentage: 100,
			},
			{
				ID:       "507f1f77bcf86cd799439014",
				Title:    "A new Go-powered Reddit clone",
				Type:     "text",
				Text:     "Our first posts are now served by a Go backend!",
				Category: "news",
				Author:   &User{ID: "507f1f77bcf86cd799439015", Username: "bob"},
				Created:  time.Date(2026, time.November, 2, 11, 0, 0, 0, time.UTC),
				Votes:    []*Vote{},
				Comments: []*Comment{},
			},
		},
	}
}

func (r *Repository) List() []*Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.posts == nil {
		return []*Post{}
	}
	return r.posts
}
