package v1

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductReviewCreate(ctx context.Context, request _gen.V1ProductReviewCreateRequestObject) (_gen.V1ProductReviewCreateResponseObject, error) {
	if request.Body == nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, fmt.Errorf("request body is empty"))
	}

	review, err := c.reviewService.CreateReview(ctx, domain.CreateReviewQuery{
		ProductID: request.ProductId,
		FirstName: request.Body.FirstName,
		LastName:  request.Body.LastName,
		Text:      request.Body.Text,
		Rating:    uint8(request.Body.Rating),
	})

	if err != nil {
		return nil, echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return _gen.V1ProductReviewCreate200JSONResponse{
		ReviewResponseJSONResponse: responses.ReviewToReponse(review),
	}, nil
}
