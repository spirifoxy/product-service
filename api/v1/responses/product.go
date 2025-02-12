package responses

import (
	"github.com/spirifoxy/product-service/api/v1/_gen"
	"github.com/spirifoxy/product-service/domain"
)

func ProductsToReponse(products []domain.Product) _gen.ProductsResponseJSONResponse {
	respProducts := make([]_gen.Product, len(products))
	for i, p := range products {
		respProducts[i] = productToGen(p)
	}

	return _gen.ProductsResponseJSONResponse{
		Products: respProducts,
	}
}

func ProductToReponse(product domain.Product) _gen.ProductResponseJSONResponse {
	return _gen.ProductResponseJSONResponse(productToGen(product))
}

func productToGen(product domain.Product) _gen.Product {
	return _gen.Product{
		Id:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		PriceCents:  product.PriceCents,
		Rating:      float32(product.AverageRating),
	}
}
