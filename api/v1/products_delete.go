package v1

import (
	"context"

	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductDelete(ctx context.Context, request _gen.V1ProductDeleteRequestObject) (_gen.V1ProductDeleteResponseObject, error) {
	err := c.productService.DeleteProduct(
		ctx,
		request.ProductId,
	)

	if err != nil {
		switch err.(type) {
		case domain.NotFoundError:
			return _gen.V1ProductDelete404JSONResponse{
				ErrorResponseJSONResponse: _gen.ErrorResponseJSONResponse{
					Message: err.Error(),
				},
			}, nil
		}

		return _gen.V1ProductDelete500JSONResponse{
			Message: err.Error(),
		}, nil
	}

	return _gen.V1ProductDelete204Response{}, nil
}
