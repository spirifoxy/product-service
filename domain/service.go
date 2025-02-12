package domain

import "context"

type ProductService interface {
	GetProduct(ctx context.Context, id int64) (Product, error)
	ListProducts(ctx context.Context, offset, limit int32) ([]Product, error)
	CreateProduct(ctx context.Context, query CreateProductQuery) (Product, error)
	UpdateProduct(ctx context.Context, query UpdateProductQuery) (Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

type CreateProductQuery struct {
	Name        string
	Description string
	PriceCents  int64
}

type UpdateProductQuery struct {
	ID          int64
	Name        *string
	Description *string
	PriceCents  *int64
}

type ReviewService interface {
	ListReviews(ctx context.Context, productID int64, offset, limit int32) ([]Review, error)
	CreateReview(ctx context.Context, query CreateReviewQuery) (Review, error)
	UpdateReview(ctx context.Context, query UpdateReviewQuery) (Review, error)
	DeleteReview(ctx context.Context, id int64) error
}

type CreateReviewQuery struct {
	ProductID int64
	FirstName string
	LastName  string
	Text      string
	Rating    uint8
}

type UpdateReviewQuery struct {
	ID        int64
	FirstName *string
	LastName  *string
	Text      *string
	Rating    *uint8
}

type NotificationService interface {
	PublishReviewEvent(ctx context.Context, eventType EventType, review Review) error
}

type CacheService interface {
	CacheProduct(ctx context.Context, product Product) error
	GetCachedProduct(ctx context.Context, id int64) (*Product, error)
	InvalidateProduct(ctx context.Context, id int64) error
	CacheReviews(ctx context.Context, productID int64, reviews []Review) error
	GetCachedReviews(ctx context.Context, productID int64) ([]Review, error)
	InvalidateReviews(ctx context.Context, productID int64) error
}
