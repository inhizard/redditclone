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
	UpvotePercentage int        `json:"upvotePercentage"`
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

func (p *Post) Vote(userID string, vote int) {
	existingVoteIndex := -1
	for i, v := range p.Votes {
		if v.User == userID {
			existingVoteIndex = i
			break
		}
	}

	if existingVoteIndex != -1 {
		existingVote := p.Votes[existingVoteIndex]
		p.Score -= existingVote.Vote
		if vote == 0 {
			p.Votes = append(p.Votes[:existingVoteIndex], p.Votes[existingVoteIndex+1:]...)
		} else {
			p.Score += vote
			existingVote.Vote = vote
		}
	} else if vote != 0 {
		p.Score += vote
		p.Votes = append(p.Votes, &Vote{User: userID, Vote: vote})
	}
}

func (p *Post) CalculateUpvotePercentage() {
	upvotes := 0
	downvotes := 0
	for _, v := range p.Votes {
		switch v.Vote {
		case 1:
			upvotes++
		case -1:
			downvotes++
		}
	}
	totalVotes := upvotes + downvotes
	if totalVotes == 0 {
		p.UpvotePercentage = 0
		return
	}
	p.UpvotePercentage = (upvotes * 100) / totalVotes
}
