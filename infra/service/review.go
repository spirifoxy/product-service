package service

import (
	"context"
	"time"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
)

type ReviewService struct {
	reviewRepo repository.ReviewRepository
}

func NewReviewService(
	reviewRepo repository.ReviewRepository,
) *ReviewService {
	return &ReviewService{
		reviewRepo: reviewRepo,
	}
}

func (s *ReviewService) ListReviews(ctx context.Context, productID int64, offset, limit int) ([]domain.Review, error) {
	reviews, err := s.reviewRepo.ListReviews(ctx, productID, offset, limit)
	if err != nil {
		return nil, err
	}

	return reviews, nil
}

func (s *ReviewService) CreateReview(ctx context.Context, query domain.CreateReviewQuery) (domain.Review, error) {
	now := time.Now()
	return s.reviewRepo.CreateReview(ctx, repository.CreateReview{
		ProductID: query.ProductID,
		FirstName: query.FirstName,
		LastName:  query.LastName,
		Text:      query.Text,
		Rating:    query.Rating,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

func (s *ReviewService) UpdateReview(ctx context.Context, query domain.UpdateReviewQuery) (domain.Review, error) {
	if query.FirstName == nil && query.LastName == nil && query.Text == nil && query.Rating == nil {
		return domain.Review{}, domain.NewValidationError("need to provide at least one field")
	}

	return s.reviewRepo.UpdateReview(ctx, repository.UpdateReview{
		ID:        query.ID,
		FirstName: query.FirstName,
		LastName:  query.LastName,
		Text:      query.Text,
		Rating:    query.Rating,
		UpdatedAt: time.Now(),
	})
}

func (s *ReviewService) DeleteReview(ctx context.Context, id int64) error {
	return s.reviewRepo.DeleteReview(ctx, id)
}
