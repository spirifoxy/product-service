package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
)

func ptr[T any](v T) *T {
	return &v
}

func TestReviewServiceIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	services := setupTestServices(t)
	defer services.cleanup()

	ctx := context.Background()

	// create a product in the database
	pool := services.db.(*repository.PostgresRepository).GetConn()
	_, err := pool.Exec(ctx,
		"INSERT INTO products (id, name, description, price_cents) VALUES ($1, $2, $3, $4)",
		1, "Test Product", "Test Description", 9999)
	require.NoError(t, err)

	cleanupReviews := func(t *testing.T) {
		pool := services.db.(*repository.PostgresRepository).GetConn()
		_, err := pool.Exec(ctx, "DELETE FROM reviews")
		require.NoError(t, err)
		_, err = pool.Exec(ctx, "DELETE FROM product_ratings")
		require.NoError(t, err)
	}

	t.Run("full review lifecycle", func(t *testing.T) {
		cleanupReviews(t)
		// Create a review
		review, err := services.reviewService.CreateReview(ctx, domain.CreateReviewQuery{
			ProductID: 1,
			FirstName: "Name1",
			LastName:  "Lastname1",
			Text:      "Great",
			Rating:    5,
		})
		require.NoError(t, err)
		assert.Equal(t, "Name1", review.FirstName)
		assert.Equal(t, "Lastname1", review.LastName)
		assert.Equal(t, "Great", review.Text)
		assert.Equal(t, uint8(5), review.Rating)

		time.Sleep(100 * time.Millisecond) // wait for the notification to be published

		// get the review from cache
		reviews, err := services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		require.Len(t, reviews, 1)
		assert.Equal(t, review.ID, reviews[0].ID)

		// update the review
		updatedReview, err := services.reviewService.UpdateReview(ctx, domain.UpdateReviewQuery{
			ID:        review.ID,
			Text:      ptr("Updated text"),
			FirstName: ptr("UpdatedName"),
		})
		require.NoError(t, err)
		assert.Equal(t, "UpdatedName", updatedReview.FirstName)
		assert.Equal(t, "Updated text", updatedReview.Text)
		assert.Equal(t, "Lastname1", updatedReview.LastName) // unchanged
		assert.Equal(t, uint8(5), updatedReview.Rating)      // unchanged

		time.Sleep(100 * time.Millisecond)

		// verify cache was invalidated
		reviews, err = services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		require.Len(t, reviews, 1)
		assert.Equal(t, "UpdatedName", reviews[0].FirstName)
		assert.Equal(t, "Updated text", reviews[0].Text)

		// delete the review
		err = services.reviewService.DeleteReview(ctx, review.ID)
		require.NoError(t, err)

		time.Sleep(100 * time.Millisecond)

		// verify review was deleted from both DB and cache
		reviews, err = services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		assert.Empty(t, reviews)
	})

	t.Run("cache expiration", func(t *testing.T) {
		cleanupReviews(t)
		// create a review
		review, err := services.reviewService.CreateReview(ctx, domain.CreateReviewQuery{
			ProductID: 1,
			FirstName: "Name1",
			LastName:  "Lastname1",
			Text:      "Great",
			Rating:    5,
		})
		require.NoError(t, err)

		// get reviews to ensure they're cached
		reviews, err := services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		require.Len(t, reviews, 1)

		// delete the review directly from DB
		pool := services.db.(*repository.PostgresRepository).GetConn()
		_, err = pool.Exec(ctx, "DELETE FROM reviews WHERE id = $1", review.ID)
		require.NoError(t, err)

		// reviews should still be in cache
		reviews, err = services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		require.Len(t, reviews, 1)

		time.Sleep(2 * time.Second) // wait for cache to expire

		reviews, err = services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		assert.Empty(t, reviews)
	})

	t.Run("concurrent reviews", func(t *testing.T) {
		cleanupReviews(t)
		reviewCount := 5
		errCh := make(chan error, reviewCount)

		for i := 0; i < reviewCount; i++ {
			go func(i int) {
				_, err := services.reviewService.CreateReview(ctx, domain.CreateReviewQuery{
					ProductID: 1,
					FirstName: fmt.Sprintf("Name%d", i),
					LastName:  fmt.Sprintf("Lastname%d", i),
					Text:      fmt.Sprintf("Review %d", i),
					Rating:    uint8(3 + i%3),
				})
				errCh <- err
			}(i)
		}

		for i := 0; i < reviewCount; i++ {
			err := <-errCh
			require.NoError(t, err)
		}

		reviews, err := services.reviewService.ListReviews(ctx, 1, 0, 10)
		require.NoError(t, err)
		assert.Len(t, reviews, reviewCount)
	})
}
