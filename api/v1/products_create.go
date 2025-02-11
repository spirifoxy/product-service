package v1

import (
	"context"

	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductCreate(ctx context.Context, request _gen.V1ProductCreateRequestObject) (_gen.V1ProductCreateResponseObject, error) {
	product := domain.Product{
		Name:        request.Body.Name,
		Description: request.Body.Description,
		PriceCents:  request.Body.PriceCents,
	}

	err := c.productService.CreateProduct(
		ctx,
		&product,
	)

	if err != nil {
		return _gen.V1ProductCreate500JSONResponse{
			ErrorResponseJSONResponse: _gen.ErrorResponseJSONResponse{
				Message: err.Error(),
			},
		}, nil
	}

	return _gen.V1ProductCreate200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
