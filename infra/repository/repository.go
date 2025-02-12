package repository

import (
	"context"
	"time"

	"github.com/spirifoxy/product-service/domain"
)

// type TxManager interface {
// 	BeginTx(ctx context.Context) (context.Context, error)
// 	CommitTx(ctx context.Context) error
// 	RollbackTx(ctx context.Context) error
// }

type ProductRepository interface {
	GetProductByID(ctx context.Context, id int64) (domain.Product, error)
	ListProducts(ctx context.Context, offset, limit int32) ([]domain.Product, error)
	CreateProduct(ctx context.Context, query CreateProduct) (domain.Product, error)
	UpdateProduct(ctx context.Context, query UpdateProduct) (domain.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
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

type ReviewRepository interface {
	ListReviews(ctx context.Context, productID int64, offset, limit int32) ([]domain.Review, error)
	CreateReview(ctx context.Context, query CreateReview) (domain.Review, error)
	CalculateProductRating(ctx context.Context, productID int64) (float64, error)
	UpdateReview(ctx context.Context, query UpdateReview) (domain.Review, error)
	DeleteReview(ctx context.Context, id int64) (domain.Review, error)
}

type CreateReview struct {
	ProductID int64
	FirstName string
	LastName  string
	Text      string
	Rating    uint8
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateReview struct {
	ID        int64
	FirstName *string
	LastName  *string
	Text      *string
	Rating    *uint8
	UpdatedAt time.Time
}

type RatingRepository interface {
	UpdateAverageRating(ctx context.Context, productID int64, rating float64) error
	GetAverageRating(ctx context.Context, productID int64) (float64, error)
}
