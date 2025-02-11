package main

import (
	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api"
	v1 "github.com/spirifoxy/product-service/api/v1"
	"github.com/spirifoxy/product-service/infra/repository"
	"github.com/spirifoxy/product-service/infra/service"
)

func main() {
	e := echo.New()

	postgresRepo := repository.NewPostgresRepository(
		"postgres://postgres:postgres@db:5432/product_service_db?sslmode=disable",
	)
	productService := service.NewProductService(postgresRepo)

	controllers := []api.GenController{
		v1.NewController(e, productService),
	}

	for _, ctrl := range controllers {
		ctrl.Register()
	}

	e.Logger.Fatal(e.Start(":8080"))
}
