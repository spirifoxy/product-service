package v1

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductGet(ctx context.Context, request _gen.V1ProductGetRequestObject) (_gen.V1ProductGetResponseObject, error) {
	product, err := c.productService.GetProduct(
		ctx,
		request.ProductId,
	)
	if err != nil {
		status := http.StatusInternalServerError
		var notFoundErr domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			status = http.StatusNotFound
		}
		return nil, echo.NewHTTPError(status, err.Error())
	}

	return _gen.V1ProductGet200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
