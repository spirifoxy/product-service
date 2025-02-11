package domain

import "context"

type ProductService interface {
	GetProduct(ctx context.Context, id int64) (Product, error)
	ListProducts(ctx context.Context, offset, limit int) ([]Product, error)
}
