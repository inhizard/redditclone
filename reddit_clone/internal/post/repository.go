package post

import (
	"errors"
	"slices"
	"strings"
	"sync"
)

var (
	ErrPostNotFound    = errors.New("post not found")
	ErrCommentNotFound = errors.New("comment not found")
	ErrForbidden       = errors.New("not enough permissions")
)

type Repository struct {
	mu    sync.RWMutex
	posts []*Post
}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) List() []*Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.posts == nil {
		return []*Post{}
	}
	return r.posts
}

func (r *Repository) GetByID(id string) (p *Post, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, post := range r.posts {
		if post.ID == id {
			r.posts[i].Views++
			return post, nil
		}
	}

	return &Post{}, errors.New("Post not found")
}

func (r *Repository) GetByCategory(category string) []*Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.posts == nil {
		return []*Post{}
	}

	categoryPosts := make([]*Post, 0, len(r.posts))
	for _, post := range r.posts {
		if post.Category == category {
			categoryPosts = append(categoryPosts, post)
		}
	}
	return categoryPosts
}

func (r *Repository) GetByUsername(username string) []*Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Post, 0)
	for _, post := range r.posts {
		if post.Author != nil && strings.EqualFold(post.Author.Username, username) {
			result = append(result, post)
		}
	}

	slices.SortFunc(result, func(a *Post, b *Post) int {
		return b.Created.Compare(a.Created)
	})
	return result
}

func (r *Repository) AddComment(postID string, comment *Comment) (*Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, post := range r.posts {
		if post.ID == postID {
			post.Comments = append(post.Comments, comment)
			return post, nil
		}
	}
	return nil, ErrPostNotFound
}

func (r *Repository) DeleteComment(postID, commentID, actorID string) (*Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, post := range r.posts {
		if post.ID != postID {
			continue
		}

		for i, comment := range post.Comments {
			if comment.ID != commentID {
				continue
			}

			canDelete := (post.Author != nil && post.Author.ID == actorID) ||
				(comment.Author != nil && comment.Author.ID == actorID)
			if !canDelete {
				return nil, ErrForbidden
			}

			post.Comments = append(post.Comments[:i], post.Comments[i+1:]...)
			return post, nil
		}
		return nil, ErrCommentNotFound
	}
	return nil, ErrPostNotFound
}

func (r *Repository) Delete(postID, actorID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, post := range r.posts {
		if post.ID != postID {
			continue
		}

		if post.Author == nil || (post.Author.ID != actorID && !post.Author.Admin) {
			return ErrForbidden
		}

		r.posts = append(r.posts[:i], r.posts[i+1:]...)
		return nil
	}
	return ErrPostNotFound
}

func (r *Repository) Vote(postID, userID string, vote int) (*Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, post := range r.posts {
		if post.ID == postID {
			post.Vote(userID, vote)
			post.CalculateUpvotePercentage()
			return post, nil
		}
	}
	return nil, ErrPostNotFound
}

func (r *Repository) Add(post *Post) (*Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts = append(r.posts, post)
	return post, nil
}
