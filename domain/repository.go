package domain

import "context"

type ProductRepository interface {
	GetByID(ctx context.Context, id int64) (Product, error)
	List(ctx context.Context, offset, limit int) ([]Product, error)
}
