package repository

import (
	"context"
	"fmt"

	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

func (r PostgresRepository) ListReviews(ctx context.Context, productID int64, offset int, limit int) ([]domain.Review, error) {
	if limit == 0 {
		// if no limit provided, return all reviews
		limit = -1
	}

	reviews, err := r.getQueries(ctx).GetReviewsByProductID(ctx, dbgen.GetReviewsByProductIDParams{
		ProductID: productID,
		Limit:     int32(limit),
		Offset:    int32(offset),
	})
	if err != nil {
		return nil, err
	}

	result := make([]domain.Review, len(reviews))
	for i, r := range reviews {
		result[i] = mapReview(&r)
	}
	return result, nil
}

func (r PostgresRepository) CreateReview(ctx context.Context, query CreateReview) (domain.Review, error) {
	txCtx, err := r.BeginTx(ctx)
	if err != nil {
		return domain.Review{}, err
	}

	defer func() {
		err := r.RollbackTx(txCtx)
		if err != nil {
			fmt.Println(err)
		}
	}()

	qtx := r.getQueries(txCtx)
	dbReview, err := qtx.CreateReview(ctx, dbgen.CreateReviewParams{
		ProductID: query.ProductID,
		FirstName: query.FirstName,
		LastName:  query.LastName,
		Text:      query.Text,
		Rating:    int16(query.Rating),
	})
	if err != nil {
		return domain.Review{}, err
	}

	err = r.updateProductRating(txCtx, query.ProductID)
	if err != nil {
		return domain.Review{}, err
	}

	err = r.CommitTx(txCtx)
	if err != nil {
		return domain.Review{}, err
	}

	return mapReview(&dbReview), nil
}

func (r *PostgresRepository) CalculateProductRating(ctx context.Context, productID int64) (float64, error) {
	rating, err := r.getQueries(ctx).CalculateProductRating(ctx, productID)
	return rating, err
}

func (r *PostgresRepository) updateProductRating(ctx context.Context, productID int64) error {
	rating, err := r.CalculateProductRating(ctx, productID)
	if err != nil {
		return err
	}

	// TODO update product rating
	fmt.Printf("product %d rating: %f\n", productID, rating)

	return nil
}
