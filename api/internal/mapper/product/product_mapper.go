package productmapper

import (
	productresponse "oriental-systems/internal/http/response/products"
	productmodel "oriental-systems/models/product"
)

func ToProductResponse(p productmodel.ProductModel) productresponse.ProductResponse {
	return productresponse.ProductResponse{
		ID:               p.ID,
		ProductImageType: p.ProductImageType,
		ProductImage:     p.ProductImage,
		CategoryID:       p.CategoryID,
		Name:             p.Name,
		Price:            p.Price,
		Amount:           p.Amount,
		// Attribute:  p.Attribute,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

func ToProductResponseList(productList []productmodel.ProductModel) []productresponse.ProductResponse {
	productsResponse := make([]productresponse.ProductResponse, 0, len(productList))

	for _, p := range productList {
		productsResponse = append(productsResponse, ToProductResponse(p))
	}

	return productsResponse
}
