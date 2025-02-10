package main

import (
	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api"
	v1 "github.com/spirifoxy/product-service/api/v1"
)

func main() {
	e := echo.New()

	controllers := []api.GenController{
		v1.NewController(e),
	}

	for _, ctrl := range controllers {
		ctrl.Register()

	}

	e.Logger.Fatal(e.Start(":8080"))
}
