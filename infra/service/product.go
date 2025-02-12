package service

import (
	"context"
	"fmt"
	"time"

	"github.com/spirifoxy/product-service/domain"
	"github.com/spirifoxy/product-service/infra/repository"
)

type ProductService struct {
	productRepo repository.ProductRepository
}

func NewProductService(
	productRepo repository.ProductRepository,
) domain.ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

func (s *ProductService) GetProduct(ctx context.Context, id int64) (domain.Product, error) {
	product, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to get product by id: %w", err)
	}

	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context, offset, limit int32) ([]domain.Product, error) {
	products, err := s.productRepo.ListProducts(ctx, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	return products, nil
}

func (s *ProductService) CreateProduct(ctx context.Context, query domain.CreateProductQuery) (domain.Product, error) {
	now := time.Now()
	product, err := s.productRepo.CreateProduct(ctx, repository.CreateProduct{
		Name:        query.Name,
		Description: query.Description,
		PriceCents:  query.PriceCents,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		return product, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, query domain.UpdateProductQuery) (domain.Product, error) {
	if query.Name == nil && query.Description == nil && query.PriceCents == nil {
		return domain.Product{}, domain.NewValidationError("need to provide at least one field")
	}

	product, err := s.productRepo.UpdateProduct(ctx, repository.UpdateProduct{
		ID:          query.ID,
		Name:        query.Name,
		Description: query.Description,
		PriceCents:  query.PriceCents,
		UpdatedAt:   time.Now(),
	})
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id int64) error {
	err := s.productRepo.DeleteProduct(ctx, id)
	return fmt.Errorf("failed to delete product: %w", err)
}
