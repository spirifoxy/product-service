package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spirifoxy/product-service/dbgen"
)

type txKey struct{}

type txHolder struct {
	tx  pgx.Tx
	qtx *dbgen.Queries
}

type PostgresRepository struct {
	queries *dbgen.Queries
	pool    *pgxpool.Pool
}

func NewPostgresRepository(url string) (*PostgresRepository, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	return &PostgresRepository{
		queries: dbgen.New(pool),
		pool:    pool,
	}, nil
}

var _ ProductRepository = PostgresRepository{}

func (r PostgresRepository) GetConn() *pgxpool.Pool {
	return r.pool
}

func (r PostgresRepository) Shutdown() error {
	r.pool.Close()
	return nil
}

func (r PostgresRepository) BeginTx(ctx context.Context) (context.Context, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ctx, fmt.Errorf("failed to begin transaction: %w", err)
	}

	qtx := r.queries.WithTx(tx)
	ctx = context.WithValue(ctx, txKey{}, txHolder{tx, qtx})
	return ctx, nil
}

func (r PostgresRepository) CommitTx(ctx context.Context) error {
	v := ctx.Value(txKey{})
	if v == nil {
		return nil
	}

	txData := v.(txHolder)
	err := txData.tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r PostgresRepository) RollbackTx(ctx context.Context) error {
	v := ctx.Value(txKey{})
	if v == nil {
		return nil
	}

	txData := v.(txHolder)
	err := txData.tx.Rollback(ctx)
	if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}

	return nil
}

func (r PostgresRepository) getQueries(ctx context.Context) *dbgen.Queries {
	v := ctx.Value(txKey{})
	if v == nil {
		return r.queries
	}

	txData := v.(txHolder)
	return txData.qtx
}
