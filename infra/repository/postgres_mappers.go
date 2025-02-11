package repository

import (
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

func mapProduct(p *dbgen.Product) domain.Product {
	if p == nil {
		return domain.Product{}
	}

	return domain.Product{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		PriceCents:  p.PriceCents,
		CreatedAt:   p.CreatedAt.Time,
		UpdatedAt:   p.UpdatedAt.Time,
	}
}
