package v1

import (
	"context"

	"github.com/spirifoxy/product-service/api/v1/_gen"
)

func (c Controller) V1ProductsList(ctx context.Context, request _gen.V1ProductsListRequestObject) (_gen.V1ProductsListResponseObject, error) {
	return _gen.V1ProductsList200JSONResponse{
		ProductsResponseJSONResponse: _gen.ProductsResponseJSONResponse{},
	}, nil
}
