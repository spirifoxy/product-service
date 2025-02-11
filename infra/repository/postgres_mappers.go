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

func mapReview(r *dbgen.Review) domain.Review {
	if r == nil {
		return domain.Review{}
	}

	return domain.Review{
		ID:        r.ID,
		ProductID: r.ProductID,
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Text:      r.Text,
		Rating:    uint8(r.Rating),
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}
