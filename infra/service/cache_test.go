package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis"
	"github.com/spirifoxy/product-service/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRedis(t *testing.T) (*redis.Client, *miniredis.Miniredis, func()) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	return client, mr, func() {
		client.Close()
		mr.Close()
	}
}

func TestCacheServiceProductOperations(t *testing.T) {
	client, mr, cleanup := setupRedis(t)
	defer cleanup()

	cache := NewCacheService(client)
	ctx := context.Background()

	now := time.Now()
	product := domain.Product{
		ID:          1,
		Name:        "Test Product",
		Description: "Test Description",
		PriceCents:  9999,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	t.Run("cache and retrieve product", func(t *testing.T) {
		err := cache.CacheProduct(ctx, product)
		require.NoError(t, err)

		cached, err := cache.GetCachedProduct(ctx, product.ID)
		require.NoError(t, err)
		assert.Equal(t, product.ID, cached.ID)
		assert.Equal(t, product.Name, cached.Name)
		assert.Equal(t, product.Description, cached.Description)
		assert.Equal(t, product.PriceCents, cached.PriceCents)
		assert.WithinDuration(t, product.CreatedAt, cached.CreatedAt, time.Second)
		assert.WithinDuration(t, product.UpdatedAt, cached.UpdatedAt, time.Second)
	})

	t.Run("get non-existent product", func(t *testing.T) {
		cached, err := cache.GetCachedProduct(ctx, 999)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("invalidate product", func(t *testing.T) {
		err := cache.CacheProduct(ctx, product)
		require.NoError(t, err)

		err = cache.InvalidateProduct(ctx, product.ID)
		require.NoError(t, err)

		cached, err := cache.GetCachedProduct(ctx, product.ID)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("cache expiration", func(t *testing.T) {
		err := cache.CacheProduct(ctx, product)
		require.NoError(t, err)

		mr.FastForward(25 * time.Hour) // More than defaultTTL

		cached, err := cache.GetCachedProduct(ctx, product.ID)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("redis connection error", func(t *testing.T) {
		client.Close() // Simulate connection error

		err := cache.CacheProduct(ctx, product)
		require.Error(t, err)

		cached, err := cache.GetCachedProduct(ctx, product.ID)
		require.Error(t, err)
		assert.Nil(t, cached)

		err = cache.InvalidateProduct(ctx, product.ID)
		require.Error(t, err)
	})
}

func TestCacheServiceReviewOperations(t *testing.T) {
	client, mr, cleanup := setupRedis(t)
	defer cleanup()

	cache := NewCacheService(client)
	ctx := context.Background()

	reviews := []domain.Review{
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
	}

	t.Run("cache and retrieve reviews", func(t *testing.T) {
		err := cache.CacheReviews(ctx, 1, reviews)
		require.NoError(t, err)

		cached, err := cache.GetCachedReviews(ctx, 1)
		require.NoError(t, err)
		assert.Len(t, cached, len(reviews))
		for i, review := range reviews {
			assert.Equal(t, review.ID, cached[i].ID)
			assert.Equal(t, review.ProductID, cached[i].ProductID)
			assert.Equal(t, review.FirstName, cached[i].FirstName)
			assert.Equal(t, review.LastName, cached[i].LastName)
			assert.Equal(t, review.Text, cached[i].Text)
			assert.Equal(t, review.Rating, cached[i].Rating)
			assert.WithinDuration(t, review.CreatedAt, cached[i].CreatedAt, time.Second)
			assert.WithinDuration(t, review.UpdatedAt, cached[i].UpdatedAt, time.Second)
		}
	})

	t.Run("get non-existent reviews", func(t *testing.T) {
		cached, err := cache.GetCachedReviews(ctx, 999)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("cache empty reviews list", func(t *testing.T) {
		err := cache.CacheReviews(ctx, 1, []domain.Review{})
		require.NoError(t, err)

		cached, err := cache.GetCachedReviews(ctx, 1)
		require.NoError(t, err)
		assert.Empty(t, cached)
	})

	t.Run("invalidate reviews", func(t *testing.T) {
		err := cache.CacheReviews(ctx, 1, reviews)
		require.NoError(t, err)

		err = cache.InvalidateReviews(ctx, 1)
		require.NoError(t, err)

		cached, err := cache.GetCachedReviews(ctx, 1)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("cache expiration", func(t *testing.T) {
		err := cache.CacheReviews(ctx, 1, reviews)
		require.NoError(t, err)

		mr.FastForward(25 * time.Hour) // More than defaultTTL

		cached, err := cache.GetCachedReviews(ctx, 1)
		require.NoError(t, err)
		assert.Nil(t, cached)
	})

	t.Run("redis connection error", func(t *testing.T) {
		client.Close()

		err := cache.CacheReviews(ctx, 1, reviews)
		require.Error(t, err)

		cached, err := cache.GetCachedReviews(ctx, 1)
		require.Error(t, err)
		assert.Nil(t, cached)

		err = cache.InvalidateReviews(ctx, 1)
		require.Error(t, err)
	})
}
