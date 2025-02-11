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
