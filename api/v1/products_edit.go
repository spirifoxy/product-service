package v1

import (
	"context"

	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductEdit(ctx context.Context, request _gen.V1ProductEditRequestObject) (_gen.V1ProductEditResponseObject, error) {

	product := domain.Product{
		ID:          request.ProductId,
		Name:        request.Body.Name,
		Description: request.Body.Description,
		PriceCents:  request.Body.PriceCents,
	}

	err := c.productService.UpdateProduct(
		ctx,
		&product,
	)

	if err != nil {
		switch err.(type) {
		case domain.NotFoundError:
			return _gen.V1ProductEdit404JSONResponse{
				ErrorResponseJSONResponse: _gen.ErrorResponseJSONResponse{
					Message: err.Error(),
				},
			}, nil
		}

		return _gen.V1ProductEdit500JSONResponse{
			Message: err.Error(),
		}, nil
	}

	return _gen.V1ProductEdit200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
