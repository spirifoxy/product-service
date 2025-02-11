package repository

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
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
