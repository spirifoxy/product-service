package service

import (
	"context"
	"database/sql"
	"errors"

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
	if errors.Is(err, sql.ErrNoRows) {
		return product, domain.NewNotFoundError("product not found")
	}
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
