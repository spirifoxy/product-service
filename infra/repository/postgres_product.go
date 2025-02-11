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
)

func (r PostgresRepository) GetProductByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := r.queries.GetProductByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.NewNotFoundError(ErrMsgProductNotFound)
	}
	if err != nil {
		return domain.Product{}, err
	}

	return mapProduct(&p), nil
}

func (r PostgresRepository) ListProducts(ctx context.Context, offset int, limit int) ([]domain.Product, error) {
	products, err := r.queries.ListProducts(ctx, dbgen.ListProductsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	result := make([]domain.Product, len(products))
	for i, p := range products {
		result[i] = mapProduct(&p)
	}
	return result, nil
}

func (r PostgresRepository) CreateProduct(ctx context.Context, query CreateProduct) (domain.Product, error) {
	p, err := r.queries.CreateProduct(ctx, dbgen.CreateProductParams{
		Name:        query.Name,
		Description: query.Description,
		PriceCents:  query.PriceCents,
	})

	product := mapProduct(&p)
	return product, err
}

func (r PostgresRepository) UpdateProduct(ctx context.Context, query UpdateProduct) (domain.Product, error) {
	var price pgtype.Int8
	if query.PriceCents != nil {
		if err := price.Scan(*query.PriceCents); err != nil {
			return domain.Product{}, err
		}
	}

	var name pgtype.Text
	if query.Name != nil {
		if err := name.Scan(*query.Name); err != nil {
			return domain.Product{}, err
		}
	}
	var description pgtype.Text
	if query.Description != nil {
		if err := description.Scan(*query.Description); err != nil {
			return domain.Product{}, err
		}
	}
	var updatedAt pgtype.Timestamp
	if err := updatedAt.Scan(query.UpdatedAt); err != nil {
		return domain.Product{}, err
	}

	p, err := r.queries.UpdateProduct(ctx, dbgen.UpdateProductParams{
		ID:          query.ID,
		Name:        name,
		Description: description,
		PriceCents:  price,
		UpdatedAt:   updatedAt,
	})
	product := mapProduct(&p)
	if errors.Is(err, sql.ErrNoRows) {
		return product, domain.NewNotFoundError(ErrMsgProductNotFound)
	}

	return product, err
}

func (r PostgresRepository) DeleteProduct(ctx context.Context, id int64) error {
	err := r.queries.DeleteProduct(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError(ErrMsgProductNotFound)
	}

	return err
}
