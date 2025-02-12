package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis"
	"github.com/spirifoxy/product-service/domain"
)

type NotificationEvent struct {
	Type      domain.EventType `json:"type"`
	ProductID int64            `json:"product_id"`
	Review    ReviewEventModel `json:"review"`
}

type redisNotificationService struct {
	client        *redis.Client
	channelPrefix string
}

func NewNotificationService(client *redis.Client, channelPrefix string) domain.NotificationService {
	return &redisNotificationService{
		client:        client,
		channelPrefix: channelPrefix,
	}
}

func (s *redisNotificationService) PublishReviewEvent(
	_ context.Context,
	eventType domain.EventType,
	review domain.Review,
) error {
	event := NotificationEvent{
		Type:      eventType,
		ProductID: review.ProductID,
		Review:    ReviewToEventModel(review),
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal review event: %w", err)
	}

	channel := fmt.Sprintf("%s:%d", s.channelPrefix, review.ProductID)
	err = s.client.Publish(channel, data).Err()
	if err != nil {
		return fmt.Errorf("failed to publish review event: %w", err)
	}

	return nil
}

type ReviewEventModel struct {
	ID        int64     `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Text      string    `json:"text"`
	Rating    uint8     `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ReviewToEventModel(review domain.Review) ReviewEventModel {
	return ReviewEventModel{
		ID:        review.ID,
		FirstName: review.FirstName,
		LastName:  review.LastName,
		Text:      review.Text,
		Rating:    review.Rating,
		CreatedAt: review.CreatedAt,
		UpdatedAt: review.UpdatedAt,
	}
}
