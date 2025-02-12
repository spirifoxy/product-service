package repository

import (
	"context"
	"database/sql"
	"errors"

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
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.NewNotFoundError(ErrMsgProductNotFound)
	}
	if err != nil {
		return domain.Product{}, err
	}

	return mapProduct(p.Product, p.AverageRating)
}

func (r PostgresRepository) ListProducts(ctx context.Context, offset int, limit int) ([]domain.Product, error) {
	products, err := r.getQueries(ctx).ListProducts(ctx, dbgen.ListProductsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	result := make([]domain.Product, len(products))
	for i, p := range products {
		r, err := mapProduct(p.Product, p.AverageRating)
		if err != nil {
			return nil, err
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
		return domain.Product{}, err
	}

	rating := pgtype.Numeric{} // no reviews for the fresh product
	return mapProduct(p, rating)
}

func (r PostgresRepository) UpdateProduct(ctx context.Context, query UpdateProduct) (domain.Product, error) {
	dbQuery, err := editProductQueryToDB(query)
	if err != nil {
		return domain.Product{}, err
	}

	p, err := r.getQueries(ctx).UpdateProduct(ctx, dbQuery)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.NewNotFoundError(ErrMsgReviewNotFound)
	}

	return mapProduct(p.Product, p.AverageRating)
}

func (r PostgresRepository) DeleteProduct(ctx context.Context, id int64) error {
	err := r.getQueries(ctx).DeleteProduct(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError(ErrMsgReviewNotFound)
	}

	return err
}
