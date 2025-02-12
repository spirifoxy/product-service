package repository

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/spirifoxy/product-service/dbgen"
)

type txKey struct{}

type txHolder struct {
	tx  pgx.Tx
	qtx *dbgen.Queries
}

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

var _ ProductRepository = PostgresRepository{}

func (r PostgresRepository) Shutdown() error {
	if err := r.conn.Close(context.Background()); err != nil {
		return fmt.Errorf("failed to close connection: %w", err)
	}

	return nil
}

func (r PostgresRepository) BeginTx(ctx context.Context) (context.Context, error) {
	tx, err := r.conn.Begin(ctx)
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
	if err != nil {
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
