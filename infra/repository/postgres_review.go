package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

func (r PostgresRepository) ListReviews(ctx context.Context, productID int64, offset int32, limit int32) ([]domain.Review, error) {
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
		return nil, fmt.Errorf("failed to list reviews: %w", err)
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
		return domain.Review{}, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err := r.RollbackTx(txCtx); err != nil {
			log.Printf("failed to rollback transaction: %v\n", err)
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
		return domain.Review{}, fmt.Errorf("failed to create review: %w", err)
	}

	err = r.updateProductRating(txCtx, query.ProductID)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to update product rating: %w", err)
	}

	err = r.CommitTx(txCtx)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return mapReview(&dbReview), nil
}

func (r PostgresRepository) CalculateProductRating(ctx context.Context, productID int64) (float64, error) {
	rating, err := r.getQueries(ctx).CalculateProductRating(ctx, productID)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate product rating: %w", err)
	}
	return rating, nil
}

func (r PostgresRepository) UpdateReview(ctx context.Context, query UpdateReview) (domain.Review, error) {
	dbQuery, err := editReviewQueryToDB(query)
	if err != nil {
		return domain.Review{}, err
	}

	txCtx, err := r.BeginTx(ctx)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := r.RollbackTx(txCtx); err != nil {
			log.Printf("failed to rollback transaction: %v\n", err)
		}
	}()

	qtx := r.getQueries(txCtx)
	dbReview, err := qtx.UpdateReview(ctx, dbQuery)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Review{}, domain.NewNotFoundError(ErrMsgReviewNotFound)
		}
		return domain.Review{}, fmt.Errorf("failed to update review: %w", err)
	}

	err = r.updateProductRating(txCtx, dbReview.ProductID)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to update product rating: %w", err)
	}

	err = r.CommitTx(txCtx)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	review := mapReview(&dbReview)
	return review, nil
}

func (r PostgresRepository) DeleteReview(ctx context.Context, id int64) (domain.Review, error) {
	txCtx, err := r.BeginTx(ctx)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := r.RollbackTx(txCtx); err != nil {
			log.Printf("failed to rollback transaction: %v\n", err)
		}
	}()

	qtx := r.getQueries(txCtx)
	dbReview, err := qtx.DeleteReview(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Review{}, domain.NewNotFoundError(ErrMsgReviewNotFound)
		}
		return domain.Review{}, fmt.Errorf("failed to delete review: %w", err)
	}

	err = r.updateProductRating(txCtx, dbReview.ProductID)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to update product rating: %w", err)
	}

	err = r.CommitTx(txCtx)
	if err != nil {
		return domain.Review{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	review := mapReview(&dbReview)
	return review, nil
}

func (r PostgresRepository) updateProductRating(ctx context.Context, productID int64) error {
	rating, err := r.CalculateProductRating(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to calculate product rating: %w", err)
	}

	var ratingNumeric pgtype.Numeric
	if err := ratingNumeric.Scan(strconv.FormatFloat(rating, 'f', 2, 64)); err != nil {
		return fmt.Errorf("failed to scan rating numeric: %w", err)
	}
	var updatedAt pgtype.Timestamp
	if err := updatedAt.Scan(time.Now()); err != nil {
		return fmt.Errorf("failed to scan updated at timestamp: %w", err)
	}

	err = r.getQueries(ctx).UpsertProductRating(ctx, dbgen.UpsertProductRatingParams{
		ProductID:     productID,
		AverageRating: ratingNumeric,
		UpdatedAt:     updatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to upsert product rating: %w", err)
	}
	return nil
}
