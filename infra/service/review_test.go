package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/spirifoxy/product-service/tool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var (
	errCache  = errors.New("cache error")
	errNotify = errors.New("notification error")
	errSQL    = errors.New("sql error")
	errRepo   = errors.New("repository error")
)

func ptr[T any](v T) *T {
	return &v
}

func TestReviewServiceCreateReview(t *testing.T) {
	mockRepo := &tool.MockReviewRepository{}
	mockNotification := &tool.MockNotificationService{}
	mockCache := &tool.MockCacheService{}

	service := NewReviewService(mockRepo, mockNotification, mockCache)
	ctx := context.Background()

	testCases := []struct {
		name          string
		input         domain.CreateReviewQuery
		setupMocks    func()
		expectedError bool
	}{
		{
			name: "successful creation",
			input: domain.CreateReviewQuery{
				ProductID: 1,
				FirstName: "Qwe",
				LastName:  "Rty",
				Text:      "Great",
				Rating:    5,
			},
			setupMocks: func() {
				expectedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					FirstName: "Qwe",
					LastName:  "Rty",
					Text:      "Great",
					Rating:    5,
				}

				mockRepo.On("CreateReview", ctx, mock.AnythingOfType("repository.CreateReview")).
					Return(expectedReview, nil)
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil)
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(nil)
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewCreated, expectedReview).
					Return(nil)
			},
			expectedError: false,
		},
		{
			name: "error from repository",
			input: domain.CreateReviewQuery{
				ProductID: 1,
				FirstName: "Qwe",
				LastName:  "Rty",
				Text:      "Great",
				Rating:    5,
			},
			setupMocks: func() {
				mockRepo.On("CreateReview", ctx, mock.AnythingOfType("repository.CreateReview")).
					Return(domain.Review{}, errSQL)
			},
			expectedError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setupMocks()

			_, err := service.CreateReview(ctx, tc.input)

			if tc.expectedError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
			mockNotification.AssertExpectations(t)
			mockCache.AssertExpectations(t)

			mockRepo.ExpectedCalls = nil
			mockNotification.ExpectedCalls = nil
			mockCache.ExpectedCalls = nil
		})
	}
}

func TestReviewServiceListReviews(t *testing.T) {
	mockRepo := &tool.MockReviewRepository{}
	mockNotification := &tool.MockNotificationService{}
	mockCache := &tool.MockCacheService{}

	service := NewReviewService(mockRepo, mockNotification, mockCache)
	ctx := context.Background()

	testReviews := []domain.Review{
		{
			ID:        1,
			ProductID: 1,
			FirstName: "Name1",
			LastName:  "Lastname1",
			Text:      "Great",
			Rating:    5,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        2,
			ProductID: 1,
			FirstName: "Name2",
			LastName:  "Lastname2",
			Text:      "Good",
			Rating:    4,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        3,
			ProductID: 1,
			FirstName: "Name3",
			LastName:  "Lastname3",
			Text:      "Meh",
			Rating:    3,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	t.Run("get from cache with pagination", func(t *testing.T) {
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(testReviews, nil).Once()

		// Test first page
		reviews, err := service.ListReviews(ctx, 1, 0, 2)
		require.NoError(t, err)
		assert.Equal(t, testReviews[:2], reviews)
		mockRepo.AssertNotCalled(t, "ListReviews")

		// Test second page
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(testReviews, nil).Once()
		reviews, err = service.ListReviews(ctx, 1, 2, 2)
		require.NoError(t, err)
		assert.Equal(t, testReviews[2:], reviews)

		// Test offset beyond available reviews
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(testReviews, nil).Once()
		reviews, err = service.ListReviews(ctx, 1, 3, 2)
		require.NoError(t, err)
		assert.Empty(t, reviews)
	})

	t.Run("get from repository with cache error", func(t *testing.T) {
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(nil, errCache).Once()
		mockRepo.On("ListReviews", ctx, int64(1), int32(0), int32(10)).Return(testReviews, nil).Once()
		mockCache.On("CacheReviews", ctx, int64(1), testReviews).Return(nil).Once()

		reviews, err := service.ListReviews(ctx, 1, 0, 10)

		require.NoError(t, err)
		assert.Equal(t, testReviews, reviews)
	})

	t.Run("repository error", func(t *testing.T) {
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(nil, nil).Once()
		mockRepo.On("ListReviews", ctx, int64(1), int32(0), int32(10)).Return([]domain.Review(nil), errRepo).Once()

		reviews, err := service.ListReviews(ctx, 1, 0, 10)

		require.Error(t, err)
		assert.Nil(t, reviews)
		assert.ErrorContains(t, err, "failed to list reviews")
	})

	t.Run("cache update error after repository success", func(t *testing.T) {
		mockCache.On("GetCachedReviews", ctx, int64(1)).Return(nil, nil).Once()
		mockRepo.On("ListReviews", ctx, int64(1), int32(0), int32(10)).Return(testReviews, nil).Once()
		mockCache.On("CacheReviews", ctx, int64(1), testReviews).Return(errCache).Once()

		reviews, err := service.ListReviews(ctx, 1, 0, 10)

		// Should still succeed even if caching fails
		require.NoError(t, err)
		assert.Equal(t, testReviews, reviews)
	})
}

func TestReviewServiceUpdateReview(t *testing.T) {
	mockRepo := &tool.MockReviewRepository{}
	mockNotification := &tool.MockNotificationService{}
	mockCache := &tool.MockCacheService{}

	service := NewReviewService(mockRepo, mockNotification, mockCache)
	ctx := context.Background()

	testCases := []struct {
		name       string
		input      domain.UpdateReviewQuery
		setupMocks func()
		validate   func(t *testing.T, review domain.Review, err error)
	}{
		{
			name: "successful update - all fields",
			input: domain.UpdateReviewQuery{
				ID:        1,
				FirstName: ptr("Name1"),
				LastName:  ptr("Lastname1"),
				Text:      ptr("Updated text"),
				Rating:    ptr(uint8(4)),
			},
			setupMocks: func() {
				updatedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					FirstName: "Name1",
					LastName:  "Lastname1",
					Text:      "Updated text",
					Rating:    4,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("UpdateReview", ctx, mock.MatchedBy(func(r repository.UpdateReview) bool {
					return r.ID == 1 &&
						*r.FirstName == "Name1" &&
						*r.LastName == "Lastname1" &&
						*r.Text == "Updated text" &&
						*r.Rating == 4
				})).Return(updatedReview, nil).Once()

				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil).Once()
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(nil).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewUpdated, updatedReview).Return(nil).Once()
			},
			validate: func(t *testing.T, review domain.Review, err error) {
				require.NoError(t, err)
				assert.Equal(t, "Name1", review.FirstName)
				assert.Equal(t, "Lastname1", review.LastName)
				assert.Equal(t, "Updated text", review.Text)
				assert.Equal(t, uint8(4), review.Rating)
			},
		},
		{
			name: "successful update - text only",
			input: domain.UpdateReviewQuery{
				ID:   1,
				Text: ptr("Updated text only"),
			},
			setupMocks: func() {
				updatedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					FirstName: "Name1",
					LastName:  "Lastname1",
					Text:      "Updated text only",
					Rating:    5,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("UpdateReview", ctx, mock.MatchedBy(func(r repository.UpdateReview) bool {
					return r.ID == 1 &&
						r.FirstName == nil &&
						r.LastName == nil &&
						*r.Text == "Updated text only" &&
						r.Rating == nil
				})).Return(updatedReview, nil).Once()

				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewUpdated, updatedReview).Return(nil).Once()
			},
			validate: func(t *testing.T, review domain.Review, err error) {
				require.NoError(t, err)
				assert.Equal(t, "Updated text only", review.Text)
			},
		},
		{
			name: "validation error - no fields",
			input: domain.UpdateReviewQuery{
				ID: 1,
			},
			setupMocks: func() {},
			validate: func(t *testing.T, _ domain.Review, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "need to provide at least one field")
				var ve domain.ValidationError
				assert.ErrorAs(t, err, &ve)
			},
		},
		{
			name: "repository error",
			input: domain.UpdateReviewQuery{
				ID:   1,
				Text: ptr("Updated text"),
			},
			setupMocks: func() {
				mockRepo.On("UpdateReview", ctx, mock.Anything).Return(domain.Review{}, errRepo).Once()
			},
			validate: func(t *testing.T, _ domain.Review, err error) {
				require.Error(t, err)
				assert.ErrorContains(t, err, "failed to update review")
			},
		},
		{
			name: "cache error - continue on error",
			input: domain.UpdateReviewQuery{
				ID:     1,
				Rating: ptr(uint8(3)),
			},
			setupMocks: func() {
				updatedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					Rating:    3,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("UpdateReview", ctx, mock.Anything).Return(updatedReview, nil).Once()
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(errCache).Once()
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(errCache).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewUpdated, updatedReview).Return(nil).Once()
			},
			validate: func(t *testing.T, review domain.Review, err error) {
				require.NoError(t, err)
				assert.Equal(t, uint8(3), review.Rating)
			},
		},
		{
			name: "notification error",
			input: domain.UpdateReviewQuery{
				ID:   1,
				Text: ptr("Updated text"),
			},
			setupMocks: func() {
				updatedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					Text:      "Updated text",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("UpdateReview", ctx, mock.Anything).Return(updatedReview, nil).Once()
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewUpdated, updatedReview).Return(errNotify).Once()
			},
			validate: func(t *testing.T, _ domain.Review, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "failed to publish review event")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			mockNotification.ExpectedCalls = nil
			mockCache.ExpectedCalls = nil

			tc.setupMocks()

			review, err := service.UpdateReview(ctx, tc.input)
			tc.validate(t, review, err)

			mockRepo.AssertExpectations(t)
			mockNotification.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}

func TestReviewServiceDeleteReview(t *testing.T) {
	mockRepo := &tool.MockReviewRepository{}
	mockNotification := &tool.MockNotificationService{}
	mockCache := &tool.MockCacheService{}

	service := NewReviewService(mockRepo, mockNotification, mockCache)
	ctx := context.Background()

	testCases := []struct {
		name       string
		input      int64
		setupMocks func()
		validate   func(t *testing.T, err error)
	}{
		{
			name:  "successful deletion",
			input: 1,
			setupMocks: func() {
				deletedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					FirstName: "Name1",
					LastName:  "Lastname1",
					Text:      "Review text",
					Rating:    4,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("DeleteReview", ctx, int64(1)).Return(deletedReview, nil).Once()
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil).Once()
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(nil).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewDeleted, deletedReview).Return(nil).Once()
			},
			validate: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:  "repository error",
			input: 1,
			setupMocks: func() {
				mockRepo.On("DeleteReview", ctx, int64(1)).Return(domain.Review{}, errRepo).Once()
			},
			validate: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.ErrorContains(t, err, "failed to delete review")
			},
		},
		{
			name:  "cache error - continue on error",
			input: 1,
			setupMocks: func() {
				deletedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("DeleteReview", ctx, int64(1)).Return(deletedReview, nil).Once()
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(errCache).Once()
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(errCache).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewDeleted, deletedReview).Return(nil).Once()
			},
			validate: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:  "notification error",
			input: 1,
			setupMocks: func() {
				deletedReview := domain.Review{
					ID:        1,
					ProductID: 1,
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}

				mockRepo.On("DeleteReview", ctx, int64(1)).Return(deletedReview, nil).Once()
				mockCache.On("InvalidateReviews", ctx, int64(1)).Return(nil).Once()
				mockCache.On("InvalidateProduct", ctx, int64(1)).Return(nil).Once()
				mockNotification.On("PublishReviewEvent", ctx, domain.EventTypeReviewDeleted, deletedReview).Return(errNotify).Once()
			},
			validate: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "failed to publish review event")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo.ExpectedCalls = nil
			mockNotification.ExpectedCalls = nil
			mockCache.ExpectedCalls = nil

			tc.setupMocks()

			err := service.DeleteReview(ctx, tc.input)
			tc.validate(t, err)

			mockRepo.AssertExpectations(t)
			mockNotification.AssertExpectations(t)
			mockCache.AssertExpectations(t)
		})
	}
}
