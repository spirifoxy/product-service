package v1

import (
	"context"

	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
)

func (c Controller) V1ProductsList(ctx context.Context, request _gen.V1ProductsListRequestObject) (_gen.V1ProductsListResponseObject, error) {
	offset := 0
	if request.Params.Offset != nil {
		offset = *request.Params.Offset
	}

	limit := 100
	if request.Params.Limit != nil {
		limit = *request.Params.Limit
	}

	products, err := c.productService.ListProducts(
		ctx,
		offset,
		limit,
	)
	if err != nil {
		return _gen.V1ProductsList500JSONResponse{
			ErrorResponseJSONResponse: _gen.ErrorResponseJSONResponse{
				Message: err.Error(),
			},
		}, nil
	}

	return _gen.V1ProductsList200JSONResponse{
		ProductsResponseJSONResponse: responses.ProductsToReponse(products),
	}, nil
}
