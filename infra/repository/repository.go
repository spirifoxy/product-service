package repository

import (
	"context"
	"time"

	"github.com/spirifoxy/product-service/domain"
)

type ProductRepository interface {
	GetByID(ctx context.Context, id int64) (domain.Product, error)
	List(ctx context.Context, offset, limit int) ([]domain.Product, error)
	Create(ctx context.Context, query CreateProduct) (domain.Product, error)
	Update(ctx context.Context, query UpdateProduct) (domain.Product, error)
	Delete(ctx context.Context, id int64) error
}

type CreateProduct struct {
	Name        string
	Description string
	PriceCents  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UpdateProduct struct {
	ID          int64
	Name        *string
	Description *string
	PriceCents  *int64
	UpdatedAt   time.Time
}
