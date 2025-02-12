package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-redis/redis"
	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api"
	v1 "github.com/spirifoxy/product-service/api/v1"
	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/external"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/spirifoxy/product-service/infra/service"
)

const (
	ReviewChannelPrefix = "review_events"
)

func main() {
	e := echo.New()

	dbHost := getEnv("DB_HOST", "localhost")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "product_service_db")
	dbPort := getEnv("DB_PORT", "5432")
	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPort := getEnv("REDIS_PORT", "6379")
	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", redisHost, redisPort),
	})
	receiver := receiverServiceSimulation(redisClient)

	postgresRepo := repository.NewPostgresRepository(dbURL)
	defer func() {
		err := postgresRepo.Shutdown()
		if err != nil {
			fmt.Println(err)
		}

		err = receiver.Unsubscribe()
		if err != nil {
			fmt.Println(err)
		}
	}()

	notificationService := service.NewNotificationService(redisClient, ReviewChannelPrefix)

	productService := service.NewProductService(postgresRepo)
	reviewService := service.NewReviewService(postgresRepo, notificationService)

	controllers := []api.GenController{
		v1.NewController(e, productService, reviewService),
	}

	for _, ctrl := range controllers {
		ctrl.Register()
	}

	port := getEnv("PORT", "8080")
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", port)))
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func receiverServiceSimulation(redisClient *redis.Client) *external.ReceiverService {
	receiver := external.NewReceiverService(redisClient)
	receiver.RegisterHandler(domain.EventTypeReviewCreated, external.CreateEventHandler)
	receiver.RegisterHandler(domain.EventTypeReviewUpdated, external.UpdateEventHandler)
	receiver.RegisterHandler(domain.EventTypeReviewDeleted, external.DeleteEventHandler)

	ctx := context.Background()
	err := receiver.Subscribe(ctx, fmt.Sprintf("%s:*", ReviewChannelPrefix))
	if err != nil {
		fmt.Println(err)
	}
	return receiver
}
