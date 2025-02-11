package responses

import (
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

func ReviewsToReponse(reviews []domain.Review) _gen.ReviewsResponseJSONResponse {
	respReviews := make([]_gen.Review, len(reviews))
	for i, r := range reviews {
		respReviews[i] = reviewToGen(r)
	}

	return _gen.ReviewsResponseJSONResponse{
		Reviews: respReviews,
	}
}

func ReviewToReponse(review domain.Review) _gen.ReviewResponseJSONResponse {
	return _gen.ReviewResponseJSONResponse(reviewToGen(review))
}

func reviewToGen(review domain.Review) _gen.Review {
	return _gen.Review{
		Id:        review.ID,
		FirstName: review.FirstName,
		LastName:  review.LastName,
		Text:      review.Text,
		Rating:    int32(review.Rating),
	}
}
