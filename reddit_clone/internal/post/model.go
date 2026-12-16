package post

import "time"

type Post struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Type             string     `json:"type"`
	Text             string     `json:"text,omitempty"`
	URL              string     `json:"url,omitempty"`
	Category         string     `json:"category"`
	Author           *User      `json:"author"`
	Created          time.Time  `json:"created"`
	Score            int        `json:"score"`
	Views            int        `json:"views"`
	Votes            []*Vote    `json:"votes"`
	Comments         []*Comment `json:"comments"`
	UpvotePercentage int        `json:"upvote_percentage"`
}

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin,omitempty"`
}

type Vote struct {
	User string `json:"user"`
	Vote int    `json:"vote"`
}

type Comment struct {
	ID      string    `json:"id"`
	Author  *User     `json:"author"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
}
