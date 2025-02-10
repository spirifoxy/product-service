package v1

import (
	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api"
	"github.com/spirifoxy/product-service/api/v1/_gen"
)

type Controller struct {
	group *echo.Group
}

func NewController(e *echo.Echo) api.GenController {
	v1 := e.Group("/v1")
	return &Controller{
		group: v1,
	}
}

func (c *Controller) Register() {
	middlewares := []_gen.StrictMiddlewareFunc{}
	strictHandler := _gen.NewStrictHandler(c, middlewares)

	_gen.RegisterHandlers(c.group, strictHandler)
}
