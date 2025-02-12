package v1

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductReviewDelete(ctx context.Context, request _gen.V1ProductReviewDeleteRequestObject) (_gen.V1ProductReviewDeleteResponseObject, error) {
	err := c.reviewService.DeleteReview(
		ctx,
		request.ReviewId,
	)
	if err != nil {
		status := http.StatusInternalServerError
		var notFoundErr domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			status = http.StatusNotFound
		}
		return nil, echo.NewHTTPError(status, err.Error())
	}
	return _gen.V1ProductReviewDelete204Response{}, nil
}
