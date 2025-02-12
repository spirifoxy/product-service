package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis"
	"github.com/spirifoxy/product-service/domain"
)

const (
	productKeyPrefix = "product:"
	reviewsKeyPrefix = "reviews:"
	defaultTTL       = 24 * time.Hour
)

type CacheService struct {
	client *redis.Client
	ttl    time.Duration
}

func (r *CacheService) SetTTL(ttl time.Duration) {
	r.ttl = ttl
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{
		client: client,
		ttl:    defaultTTL,
	}
}

func (r *CacheService) CacheProduct(_ context.Context, product domain.Product) error {
	key := fmt.Sprintf("%s%d", productKeyPrefix, product.ID)
	data, err := json.Marshal(CachedProductFromDomain(product))
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}
	err = r.client.Set(key, data, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set product: %w", err)
	}
	return nil
}

func (r *CacheService) GetCachedProduct(_ context.Context, id int64) (*domain.Product, error) {
	key := fmt.Sprintf("%s%d", productKeyPrefix, id)
	data, err := r.client.Get(key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	var cached CachedProduct
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("failed to unmarshal product: %w", err)
	}
	product := cached.ToDomain()
	return &product, nil
}

func (r *CacheService) InvalidateProduct(_ context.Context, id int64) error {
	key := fmt.Sprintf("%s%d", productKeyPrefix, id)
	err := r.client.Del(key).Err()
	if err != nil {
		return fmt.Errorf("failed to invalidate product: %w", err)
	}
	return nil
}

func (r *CacheService) CacheReviews(_ context.Context, productID int64, reviews []domain.Review) error {
	key := fmt.Sprintf("%s%d", reviewsKeyPrefix, productID)

	cachedReviews := make([]CachedReview, len(reviews))
	for i, review := range reviews {
		cachedReviews[i] = CachedReviewFromDomain(review)
	}

	data, err := json.Marshal(cachedReviews)
	if err != nil {
		return fmt.Errorf("failed to marshal reviews: %w", err)
	}

	err = r.client.Set(key, data, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set reviews: %w", err)
	}

	return nil
}

func (r *CacheService) GetCachedReviews(_ context.Context, productID int64) ([]domain.Review, error) {
	key := fmt.Sprintf("%s%d", reviewsKeyPrefix, productID)
	data, err := r.client.Get(key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get reviews: %w", err)
	}

	var cachedReviews []CachedReview
	if err := json.Unmarshal(data, &cachedReviews); err != nil {
		return nil, fmt.Errorf("failed to unmarshal reviews: %w", err)
	}

	reviews := make([]domain.Review, len(cachedReviews))
	for i, cached := range cachedReviews {
		reviews[i] = cached.ToDomain()
	}

	return reviews, nil
}

func (r *CacheService) InvalidateReviews(_ context.Context, productID int64) error {
	key := fmt.Sprintf("%s%d", reviewsKeyPrefix, productID)
	err := r.client.Del(key).Err()
	if err != nil {
		return fmt.Errorf("failed to invalidate reviews: %w", err)
	}
	return nil
}
