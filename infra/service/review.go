package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
)

type ReviewService struct {
	reviewRepo          repository.ReviewRepository
	notificationService domain.NotificationService
	cache               domain.CacheService
}

func NewReviewService(
	reviewRepo repository.ReviewRepository,
	notificationService domain.NotificationService,
	cache domain.CacheService,
) domain.ReviewService {
	return &ReviewService{
		reviewRepo:          reviewRepo,
		notificationService: notificationService,
		cache:               cache,
	}
}

func (s *ReviewService) ListReviews(ctx context.Context, productID int64, offset, limit int32) ([]domain.Review, error) {
	if cached, err := s.cache.GetCachedReviews(ctx, productID); err != nil {
		log.Printf("cache error: %v\n", err)
	} else if cached != nil {
		start := int(offset)
		end := int(offset + limit)
		if start >= len(cached) {
			return []domain.Review{}, nil
		}
		if end > len(cached) {
			end = len(cached)
		}
		return cached[start:end], nil
	}

	reviews, err := s.reviewRepo.ListReviews(ctx, productID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}

	if err := s.cache.CacheReviews(ctx, productID, reviews); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	return reviews, nil
}

func (s *ReviewService) CreateReview(ctx context.Context, query domain.CreateReviewQuery) (domain.Review, error) {
	now := time.Now()
	review, err := s.reviewRepo.CreateReview(ctx, repository.CreateReview{
		ProductID: query.ProductID,
		FirstName: query.FirstName,
		LastName:  query.LastName,
		Text:      query.Text,
		Rating:    query.Rating,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return review, fmt.Errorf("failed to create review: %w", err)
	}

	if err := s.cache.InvalidateReviews(ctx, query.ProductID); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	// Invalidate product cache since average rating changed
	if err := s.cache.InvalidateProduct(ctx, query.ProductID); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	err = s.notificationService.PublishReviewEvent(
		ctx,
		domain.EventTypeReviewCreated,
		review,
	)
	if err != nil {
		return review, fmt.Errorf("failed to publish review event: %w", err)
	}
	return review, nil
}

func (s *ReviewService) UpdateReview(ctx context.Context, query domain.UpdateReviewQuery) (domain.Review, error) {
	if query.FirstName == nil && query.LastName == nil && query.Text == nil && query.Rating == nil {
		return domain.Review{}, domain.NewValidationError("need to provide at least one field")
	}

	review, err := s.reviewRepo.UpdateReview(ctx, repository.UpdateReview{
		ID:        query.ID,
		FirstName: query.FirstName,
		LastName:  query.LastName,
		Text:      query.Text,
		Rating:    query.Rating,
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return review, fmt.Errorf("failed to update review: %w", err)
	}

	if err := s.cache.InvalidateReviews(ctx, review.ProductID); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	// If rating changed, invalidate product cache since average rating changed
	if query.Rating != nil {
		if err := s.cache.InvalidateProduct(ctx, review.ProductID); err != nil {
			log.Printf("cache error: %v\n", err)
		}
	}

	err = s.notificationService.PublishReviewEvent(
		ctx,
		domain.EventTypeReviewUpdated,
		review,
	)
	if err != nil {
		return review, fmt.Errorf("failed to publish review event: %w", err)
	}
	return review, nil
}

func (s *ReviewService) DeleteReview(ctx context.Context, id int64) error {
	review, err := s.reviewRepo.DeleteReview(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete review: %w", err)
	}

	if err := s.cache.InvalidateReviews(ctx, review.ProductID); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	if err := s.cache.InvalidateProduct(ctx, review.ProductID); err != nil {
		log.Printf("cache error: %v\n", err)
	}

	err = s.notificationService.PublishReviewEvent(
		ctx,
		domain.EventTypeReviewDeleted,
		review,
	)
	if err != nil {
		return fmt.Errorf("failed to publish review event: %w", err)
	}
	return nil
}
