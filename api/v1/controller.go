package v1

import (
	"fmt"
	"os"

	"github.com/labstack/echo/v4"
	echomw "github.com/oapi-codegen/echo-middleware"
	"github.com/spirifoxy/product-service/api"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

type Controller struct {
	group *echo.Group

	productService domain.ProductService
}

func NewController(
	e *echo.Echo,
	productService domain.ProductService,
) api.GenController {
	v1 := e.Group("/v1")

	return &Controller{
		group: v1,

		productService: productService,
	}
}

func (c *Controller) Register() {
	swagger, err := _gen.GetSwagger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading swagger spec\n: %s", err)
		os.Exit(1)
	}

	middlewares := []_gen.StrictMiddlewareFunc{}
	strictHandler := _gen.NewStrictHandler(c, middlewares)

	c.group.Use(echomw.OapiRequestValidatorWithOptions(swagger, &echomw.Options{}))
	_gen.RegisterHandlers(c.group, strictHandler)
}
