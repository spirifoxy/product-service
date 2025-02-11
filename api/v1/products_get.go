package v1

import (
	"context"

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
		switch err.(type) {
		case domain.NotFoundError:
			return _gen.V1ProductGet404JSONResponse{
				ErrorResponseJSONResponse: _gen.ErrorResponseJSONResponse{
					Message: err.Error(),
				},
			}, nil
		}

		return _gen.V1ProductGet500JSONResponse{
			Message: err.Error(),
		}, nil
	}

	return _gen.V1ProductGet200JSONResponse{
		ProductResponseJSONResponse: responses.ProductToReponse(product),
	}, nil
}
