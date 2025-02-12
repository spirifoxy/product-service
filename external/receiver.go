package external

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/go-redis/redis"
	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/service"
)

type MessageHandler func(ctx context.Context, event service.NotificationEvent) error

// ReceiverService is only a dummy "simulated" service, it's not part of the application.
type ReceiverService struct {
	client   *redis.Client
	handlers map[domain.EventType][]MessageHandler
	mux      sync.RWMutex
	pubsub   *redis.PubSub
}

func NewReceiverService(client *redis.Client) *ReceiverService {
	return &ReceiverService{
		client:   client,
		handlers: make(map[domain.EventType][]MessageHandler),
	}
}

func (s *ReceiverService) Subscribe(ctx context.Context, channelPattern string) error {
	s.pubsub = s.client.PSubscribe(channelPattern)

	go func() {
		for msg := range s.pubsub.Channel() {
			var event service.NotificationEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				log.Printf("error unmarshaling message: %v", err)
				continue
			}

			s.mux.RLock()
			handlers, exists := s.handlers[event.Type]
			s.mux.RUnlock()

			if !exists {
				log.Printf("no handlers registered for event type: %s", event.Type)
				continue
			}

			for _, handler := range handlers {
				if err := handler(ctx, event); err != nil {
					log.Printf("error handling message: %v", err)
				}
			}
		}
	}()

	return nil
}

func (s *ReceiverService) Unsubscribe() error {
	err := s.pubsub.Close()
	if err != nil {
		return fmt.Errorf("failed to close subscriber: %w", err)
	}

	return nil
}

func (s *ReceiverService) RegisterHandler(eventType domain.EventType, handler MessageHandler) {
	s.mux.Lock()
	defer s.mux.Unlock()

	s.handlers[eventType] = append(s.handlers[eventType], handler)
}

func CreateEventHandler(_ context.Context, event service.NotificationEvent) error {
	log.Printf("received create event: ProductID=%d, Text=%s",
		event.ProductID, event.Review.Text)
	return nil
}

func UpdateEventHandler(_ context.Context, event service.NotificationEvent) error {
	log.Printf("received update event: ProductID=%d, Text=%s",
		event.ProductID, event.Review.Text)
	return nil
}

func DeleteEventHandler(_ context.Context, event service.NotificationEvent) error {
	log.Printf("received delete event: ProductID=%d", event.ProductID)
	return nil
}
