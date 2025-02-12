package tool

import (
	"context"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/stretchr/testify/mock"
)

type MockReviewRepository struct {
	mock.Mock
}

func (m *MockReviewRepository) ListReviews(ctx context.Context, productID int64, offset, limit int32) ([]domain.Review, error) {
	args := m.Called(ctx, productID, offset, limit)
	return args.Get(0).([]domain.Review), args.Error(1)
}

func (m *MockReviewRepository) CreateReview(ctx context.Context, params repository.CreateReview) (domain.Review, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(domain.Review), args.Error(1)
}

func (m *MockReviewRepository) UpdateReview(ctx context.Context, params repository.UpdateReview) (domain.Review, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(domain.Review), args.Error(1)
}

func (m *MockReviewRepository) DeleteReview(ctx context.Context, id int64) (domain.Review, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Review), args.Error(1)
}

func (m *MockReviewRepository) CalculateProductRating(ctx context.Context, productID int64) (float64, error) {
	args := m.Called(ctx, productID)
	return args.Get(0).(float64), args.Error(1)
}

type MockNotificationService struct {
	mock.Mock
}

func (m *MockNotificationService) PublishReviewEvent(ctx context.Context, eventType domain.EventType, review domain.Review) error {
	args := m.Called(ctx, eventType, review)
	return args.Error(0)
}

type MockCacheService struct {
	mock.Mock
}

func (m *MockCacheService) CacheProduct(ctx context.Context, product domain.Product) error {
	args := m.Called(ctx, product)
	return args.Error(0)
}

func (m *MockCacheService) GetCachedProduct(ctx context.Context, id int64) (*domain.Product, error) {
	args := m.Called(ctx, id)
	if product := args.Get(0); product != nil {
		return product.(*domain.Product), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockCacheService) InvalidateProduct(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCacheService) CacheReviews(ctx context.Context, productID int64, reviews []domain.Review) error {
	args := m.Called(ctx, productID, reviews)
	return args.Error(0)
}

func (m *MockCacheService) GetCachedReviews(ctx context.Context, productID int64) ([]domain.Review, error) {
	args := m.Called(ctx, productID)
	if reviews := args.Get(0); reviews != nil {
		return reviews.([]domain.Review), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockCacheService) InvalidateReviews(ctx context.Context, productID int64) error {
	args := m.Called(ctx, productID)
	return args.Error(0)
}
