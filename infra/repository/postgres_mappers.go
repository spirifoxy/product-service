package repository

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spirifoxy/product-service/dbgen"
	"github.com/spirifoxy/product-service/domain"
)

func mapProduct(p dbgen.Product, rating pgtype.Numeric) (domain.Product, error) {
	ratingFloat, err := rating.Float64Value()
	if err != nil {
		return domain.Product{}, fmt.Errorf("failed to convert rating to float64: %w", err)
	}

	return domain.Product{
		ID:            p.ID,
		Name:          p.Name,
		Description:   p.Description,
		PriceCents:    p.PriceCents,
		AverageRating: ratingFloat.Float64,
		CreatedAt:     p.CreatedAt.Time,
		UpdatedAt:     p.UpdatedAt.Time,
	}, nil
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
		Rating:    uint8(r.Rating), //nolint:gosec
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}

func editProductQueryToDB(query UpdateProduct) (dbgen.UpdateProductParams, error) {
	empty := dbgen.UpdateProductParams{}
	var price pgtype.Int8
	if query.PriceCents != nil {
		if err := price.Scan(*query.PriceCents); err != nil {
			return empty, fmt.Errorf("failed to convert price to int: %w", err)
		}
	}

	var name pgtype.Text
	if query.Name != nil {
		if err := name.Scan(*query.Name); err != nil {
			return empty, fmt.Errorf("failed to convert name to string: %w", err)
		}
	}
	var description pgtype.Text
	if query.Description != nil {
		if err := description.Scan(*query.Description); err != nil {
			return empty, fmt.Errorf("failed to convert description to string: %w", err)
		}
	}
	var updatedAt pgtype.Timestamp
	if err := updatedAt.Scan(query.UpdatedAt); err != nil {
		return empty, fmt.Errorf("failed to convert updated_at to timestamp: %w", err)
	}

	return dbgen.UpdateProductParams{
		ID:          query.ID,
		Name:        name,
		Description: description,
		PriceCents:  price,
		UpdatedAt:   updatedAt,
	}, nil
}

func editReviewQueryToDB(query UpdateReview) (dbgen.UpdateReviewParams, error) {
	empty := dbgen.UpdateReviewParams{}
	var firstName pgtype.Text
	if query.FirstName != nil {
		if err := firstName.Scan(*query.FirstName); err != nil {
			return empty, fmt.Errorf("failed to convert first_name to string: %w", err)
		}
	}
	var lastName pgtype.Text
	if query.LastName != nil {
		if err := lastName.Scan(*query.LastName); err != nil {
			return empty, fmt.Errorf("failed to convert last_name to string: %w", err)
		}
	}
	var text pgtype.Text
	if query.Text != nil {
		if err := text.Scan(*query.Text); err != nil {
			return empty, fmt.Errorf("failed to convert text to string: %w", err)
		}
	}
	var rating pgtype.Int2
	if query.Rating != nil {
		if err := rating.Scan(int64(*query.Rating)); err != nil {
			return empty, fmt.Errorf("failed to convert rating to int: %w", err)
		}
	}
	var updatedAt pgtype.Timestamp
	if err := updatedAt.Scan(query.UpdatedAt); err != nil {
		return empty, fmt.Errorf("failed to convert updated_at to timestamp: %w", err)
	}

	return dbgen.UpdateReviewParams{
		ID:        query.ID,
		FirstName: firstName,
		LastName:  lastName,
		Text:      text,
		Rating:    rating,
		UpdatedAt: updatedAt,
	}, nil
}
