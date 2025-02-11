package v1

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/api/v1/responses"
	"github.com/spirifoxy/product-service/domain"
)

func (c Controller) V1ProductReviewEdit(ctx context.Context, request _gen.V1ProductReviewEditRequestObject) (_gen.V1ProductReviewEditResponseObject, error) {
	var rating *uint8
	if request.Body.Rating != nil {
		r := uint8(*request.Body.Rating)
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
		switch err.(type) {
		case domain.ValidationError:
			status = http.StatusBadRequest
		case domain.NotFoundError:
			status = http.StatusNotFound
		}
		return nil, echo.NewHTTPError(status, err.Error())
	}

	return _gen.V1ProductReviewEdit200JSONResponse{
		ReviewResponseJSONResponse: responses.ReviewToReponse(review),
	}, nil

}
