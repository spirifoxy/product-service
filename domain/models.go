package domain

import "time"

type EventType string

const (
	EventTypeReviewCreated EventType = "review_created"
	EventTypeReviewUpdated EventType = "review_updated"
	EventTypeReviewDeleted EventType = "review_deleted"
)

type Product struct {
	ID            int64
	Name          string
	Description   string
	PriceCents    int64
	AverageRating float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Review struct {
	ID        int64
	ProductID int64
	FirstName string
	LastName  string
	Text      string
	Rating    uint8
	CreatedAt time.Time
	UpdatedAt time.Time
}
