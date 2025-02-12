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

func (c Controller) V1ProductReviewEdit(ctx context.Context, request _gen.V1ProductReviewEditRequestObject) (_gen.V1ProductReviewEditResponseObject, error) {
	var rating *uint8
	requestRating := request.Body.Rating
	if requestRating != nil {
		if *requestRating < 1 || *requestRating > 5 {
			return nil, echo.NewHTTPError(http.StatusBadRequest, "rating must be between 1 and 5")
		}
		r := uint8(*requestRating) //nolint:gosec
		rating = &r
	}

	review, err := c.reviewService.UpdateReview(ctx, domain.UpdateReviewQuery{
		ID:        request.ReviewId,
		FirstName: request.Body.FirstName,
		LastName:  request.Body.LastName,
		Text:      request.Body.Text,
		Rating:    rating,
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

	return _gen.V1ProductReviewEdit200JSONResponse{
		ReviewResponseJSONResponse: responses.ReviewToReponse(review),
	}, nil
}
