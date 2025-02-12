package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

const (
	ErrMsgProductNotFound = "product not found"
	ErrMsgReviewNotFound  = "review not found"
)

func (r PostgresRepository) GetProductByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := r.getQueries(ctx).GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Product{}, domain.NewNotFoundError(ErrMsgProductNotFound)
		}
		return domain.Product{}, fmt.Errorf("failed to get product by id: %w", err)
	}

	return mapProduct(p.Product, p.AverageRating)
}

func (r PostgresRepository) ListProducts(ctx context.Context, offset, limit int32) ([]domain.Product, error) {
	products, err := r.getQueries(ctx).ListProducts(ctx, dbgen.ListProductsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	result := make([]domain.Product, len(products))
	for i, p := range products {
		r, err := mapProduct(p.Product, p.AverageRating)
		if err != nil {
			return nil, fmt.Errorf("failed to map product: %w", err)
		}

		result[i] = r
	}
	return result, nil
}

func (r PostgresRepository) CreateProduct(ctx context.Context, query CreateProduct) (domain.Product, error) {
	p, err := r.getQueries(ctx).CreateProduct(ctx, dbgen.CreateProductParams{
		Name:        query.Name,
		Description: query.Description,
		PriceCents:  query.PriceCents,
	})
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to create product: %w", err)
	}

	rating := pgtype.Numeric{} // no reviews for the fresh product
	return mapProduct(p, rating)
}

func (r PostgresRepository) UpdateProduct(ctx context.Context, query UpdateProduct) (domain.Product, error) {
	dbQuery, err := editProductQueryToDB(query)
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to edit product query to db: %w", err)
	}

	p, err := r.getQueries(ctx).UpdateProduct(ctx, dbQuery)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.NewNotFoundError(ErrMsgReviewNotFound)
	}

	return mapProduct(p.Product, p.AverageRating)
}

func (r PostgresRepository) DeleteProduct(ctx context.Context, id int64) error {
	affected, err := r.getQueries(ctx).DeleteProduct(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError(ErrMsgProductNotFound)
	}

	return nil
}
