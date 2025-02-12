package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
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

func (r PostgresRepository) UpdateReview(ctx context.Context, query UpdateReview) (domain.Review, error) {
	dbQuery, err := editReviewQueryToDB(query)
	if err != nil {
		return domain.Review{}, err
	}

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
	dbReview, err := qtx.UpdateReview(ctx, dbQuery)
	review := mapReview(&dbReview)
	if errors.Is(err, sql.ErrNoRows) {
		return review, domain.NewNotFoundError(ErrMsgReviewNotFound)
	}
	if err != nil {
		return domain.Review{}, err
	}

	err = r.updateProductRating(txCtx, dbReview.ProductID)
	if err != nil {
		return domain.Review{}, err
	}

	err = r.CommitTx(txCtx)
	if err != nil {
		return domain.Review{}, err
	}

	return review, err
}

func (r PostgresRepository) DeleteReview(ctx context.Context, id int64) error {
	txCtx, err := r.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() {
		err := r.RollbackTx(txCtx)
		if err != nil {
			fmt.Println(err)
		}
	}()

	qtx := r.getQueries(txCtx)
	dbReview, err := qtx.DeleteReview(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError(ErrMsgReviewNotFound)
	}
	if err != nil {
		return err
	}

	err = r.updateProductRating(txCtx, dbReview.ProductID)
	if err != nil {
		return err
	}

	return r.CommitTx(txCtx)
}

func (r *PostgresRepository) updateProductRating(ctx context.Context, productID int64) error {
	rating, err := r.CalculateProductRating(ctx, productID)
	if err != nil {
		return err
	}

	var ratingNumeric pgtype.Numeric
	if err := ratingNumeric.Scan(strconv.FormatFloat(rating, 'f', 2, 64)); err != nil {
		return err
	}
	var updatedAt pgtype.Timestamp
	if err := updatedAt.Scan(time.Now()); err != nil {
		return err
	}

	err = r.getQueries(ctx).UpsertProductRating(ctx, dbgen.UpsertProductRatingParams{
		ProductID:     productID,
		AverageRating: ratingNumeric,
		UpdatedAt:     updatedAt,
	})
	return err
}
