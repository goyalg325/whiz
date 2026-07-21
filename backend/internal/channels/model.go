package channels

import "time"

type Channel struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	Joined      bool      `json:"joined"`
	MemberCount int       `json:"member_count"`
}

type CreateInput struct {
	Name        string
	Description string
	CreatedBy   string
}
