package main

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api"
	v1 "github.com/spirifoxy/product-service/api/v1"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/spirifoxy/product-service/infra/service"
)

func main() {
	e := echo.New()

	postgresRepo := repository.NewPostgresRepository(
		"postgres://postgres:postgres@localhost:5432/product_service_db?sslmode=disable",
	)
	defer func() {
		err := postgresRepo.Shutdown()
		if err != nil {
			fmt.Println(err)
		}
	}()

	productService := service.NewProductService(postgresRepo)
	reviewService := service.NewReviewService(postgresRepo)

	controllers := []api.GenController{
		v1.NewController(e, productService, reviewService),
	}

	for _, ctrl := range controllers {
		ctrl.Register()
	}

	e.Logger.Fatal(e.Start(":8080"))
}
