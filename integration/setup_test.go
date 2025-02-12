package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-redis/redis"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/spirifoxy/product-service/infra/service"
)

type testServices struct {
	db            repository.ReviewRepository
	redis         *redis.Client
	reviewService domain.ReviewService
	cleanup       func()
}

func setupTestServices(t *testing.T) *testServices {
	pgContainer, err := testcontainers.GenericContainer(context.Background(), testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:17-alpine",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_USER":     "test",
				"POSTGRES_PASSWORD": "test",
				"POSTGRES_DB":       "test",
			},
			WaitingFor: wait.ForAll(
				wait.ForLog("database system is ready to accept connections"),
				wait.ForListeningPort("5432/tcp"),
			),
		},
		Started: true,
	})
	require.NoError(t, err)

	pgPort, err := pgContainer.MappedPort(context.Background(), "5432")
	require.NoError(t, err)

	pgHost, err := pgContainer.Host(context.Background())
	require.NoError(t, err)

	psqlInfo := fmt.Sprintf("postgres://test:test@%s:%d/test?sslmode=disable",
		pgHost, pgPort.Int())

	time.Sleep(2 * time.Second) // ensure db is ready

	reviewRepo, err := repository.NewPostgresRepository(psqlInfo)
	require.NoError(t, err)

	migrationFiles := []string{
		"../sql/schema/schema.sql",
	}
	for _, file := range migrationFiles {
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		_, err = reviewRepo.GetConn().Exec(context.Background(), string(content))
		require.NoError(t, err)
	}

	redisContainer, err := testcontainers.GenericContainer(context.Background(), testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForLog("Ready to accept connections"),
		},
		Started: true,
	})
	require.NoError(t, err)

	redisPort, err := redisContainer.MappedPort(context.Background(), "6379")
	require.NoError(t, err)

	redisHost, err := redisContainer.Host(context.Background())
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", redisHost, redisPort.Int()),
	})

	cacheService := service.NewCacheService(redisClient)
	cacheService.SetTTL(1 * time.Second) // short TTL for tests

	// notification service with a separate Redis client for pub/sub
	notificationRedis := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", redisHost, redisPort.Int()),
	})
	notificationService := service.NewNotificationService(notificationRedis, "test_channel")

	reviewService := service.NewReviewService(reviewRepo, notificationService, cacheService)

	return &testServices{
		db:            reviewRepo,
		redis:         redisClient,
		reviewService: reviewService,
		cleanup: func() {
			reviewRepo.Shutdown()
			redisClient.Close()
			notificationRedis.Close()
			pgContainer.Terminate(context.Background())
			redisContainer.Terminate(context.Background())
		},
	}
}
