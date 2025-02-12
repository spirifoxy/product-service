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

func (c Controller) V1ProductEdit(ctx context.Context, request _gen.V1ProductEditRequestObject) (_gen.V1ProductEditResponseObject, error) {
	product, err := c.productService.UpdateProduct(ctx, domain.UpdateProductQuery{
		ID:          request.ProductId,
		Name:        request.Body.Name,
		Description: request.Body.Description,
		PriceCents:  request.Body.PriceCents,
	})
	if err != nil {
		status := http.StatusInternalServerError
		var notFoundErr domain.NotFoundError
		var validationErr domain.ValidationError
		if errors.As(err, &notFoundErr) {
			status = http.StatusNotFound
		} else if errors.As(err, &validationErr) {
			status = http.StatusBadRequest
		}
		return nil, echo.NewHTTPError(status, err.Error())
	}

	return _gen.V1ProductEdit200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
