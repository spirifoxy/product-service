package v1

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductCreate(ctx context.Context, request _gen.V1ProductCreateRequestObject) (_gen.V1ProductCreateResponseObject, error) {
	product, err := c.productService.CreateProduct(ctx, domain.CreateProductQuery{
		Name:        request.Body.Name,
		Description: request.Body.Description,
		PriceCents:  request.Body.PriceCents,
	})

	if err != nil {
		status := http.StatusInternalServerError
		switch err.(type) {
		case domain.ValidationError:
			status = http.StatusBadRequest
		case domain.NotFoundError:
			status = http.StatusNotFound
		}
		return nil, echo.NewHTTPError(status, err.Error())
	}

	return _gen.V1ProductCreate200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
