package service

import (
	"context"
	"fmt"
	"time"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
)

type ReviewService struct {
	reviewRepo          repository.ReviewRepository
	notificationService domain.NotificationService
}

func NewReviewService(
	reviewRepo repository.ReviewRepository,
	notificationService domain.NotificationService,
) domain.ReviewService {
	return &ReviewService{
		reviewRepo:          reviewRepo,
		notificationService: notificationService,
	}
}

func (s *ReviewService) ListReviews(ctx context.Context, productID int64, offset, limit int32) ([]domain.Review, error) {
	reviews, err := s.reviewRepo.ListReviews(ctx, productID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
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

	err = s.notificationService.PublishReviewEvent(
		ctx,
		domain.EventTypeReviewDeleted,
		review,
	)
	return fmt.Errorf("failed to delete review: %w", err)
}
