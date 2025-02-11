package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

const (
	ErrMsgProductNotFound = "product not found"
)

type PostgresRepository struct {
	queries *dbgen.Queries
	conn    *pgx.Conn
}

func NewPostgresRepository(url string) *PostgresRepository {
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return &PostgresRepository{
		queries: dbgen.New(conn),
		conn:    conn,
	}
}

var _ domain.ProductRepository = PostgresRepository{}

func (r *PostgresRepository) Shutdown() error {
	if err := r.conn.Close(context.Background()); err != nil {
		return err
	}

	return nil
}

func (r PostgresRepository) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := r.queries.GetProductByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, domain.NewNotFoundError(ErrMsgProductNotFound)
	}
	if err != nil {
		return domain.Product{}, err
	}

	return mapProduct(&p), nil
}

func (r PostgresRepository) List(ctx context.Context, offset int, limit int) ([]domain.Product, error) {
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

func (r PostgresRepository) Create(ctx context.Context, product *domain.Product) error {
	createdAt := pgtype.Timestamp{}
	err := createdAt.Scan(product.CreatedAt)
	if err != nil {
		return err
	}

	p, err := r.queries.CreateProduct(ctx, dbgen.CreateProductParams{
		Name:        product.Name,
		Description: product.Description,
		PriceCents:  product.PriceCents,
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	})
	if err != nil {
		return err
	}

	product.ID = p.ID
	product.CreatedAt = p.CreatedAt.Time
	product.UpdatedAt = p.UpdatedAt.Time
	return nil
}

func (r PostgresRepository) Update(ctx context.Context, product *domain.Product) error {
	updatedAt := pgtype.Timestamp{}
	err := updatedAt.Scan(product.UpdatedAt)
	if err != nil {
		return err
	}

	p, err := r.queries.UpdateProduct(ctx, dbgen.UpdateProductParams{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		PriceCents:  product.PriceCents,
		UpdatedAt:   updatedAt,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError(ErrMsgProductNotFound)
	}
	if err != nil {
		return err
	}

	product.UpdatedAt = p.UpdatedAt.Time
	return nil
}

func (r PostgresRepository) Delete(ctx context.Context, id int64) error {
	err := r.queries.DeleteProduct(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError(ErrMsgProductNotFound)
	}

	return err
}
