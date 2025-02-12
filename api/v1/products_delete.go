package v1

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductDelete(ctx context.Context, request _gen.V1ProductDeleteRequestObject) (_gen.V1ProductDeleteResponseObject, error) {
	err := c.productService.DeleteProduct(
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

	return _gen.V1ProductDelete204Response{}, nil
}
