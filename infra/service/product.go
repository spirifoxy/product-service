package service

import (
	"context"
	"time"

	"github.com/spirifoxy/product-service/domain"
)

type ProductService struct {
	productRepo domain.ProductRepository
}

func NewProductService(
	productRepo domain.ProductRepository,
) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

func (s *ProductService) GetProduct(ctx context.Context, id int64) (domain.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return product, err
	}

	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context, offset, limit int) ([]domain.Product, error) {
	products, err := s.productRepo.List(ctx, offset, limit)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (s *ProductService) CreateProduct(ctx context.Context, product *domain.Product) error {
	now := time.Now()
	product.CreatedAt = now
	product.UpdatedAt = now
	return s.productRepo.Create(ctx, product)
}

func (s *ProductService) UpdateProduct(ctx context.Context, product *domain.Product) error {
	product.UpdatedAt = time.Now()
	return s.productRepo.Update(ctx, product)
}

func (s *ProductService) DeleteProduct(ctx context.Context, id int64) error {
	return s.productRepo.Delete(ctx, id)
}
