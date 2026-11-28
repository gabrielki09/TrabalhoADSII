package categorymapper

import (
	categoryresponse "oriental-systems/internal/http/response/categories"
	categorymodel "oriental-systems/models/category"
)

func ToCategoryResponse(c categorymodel.CategoryModel) categoryresponse.CategoryResponse {
	return categoryresponse.CategoryResponse{
		ID:        c.ID,
		Name:      c.Name,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		DeletedAt: c.DeletedAt,
	}
}

func ToCategoryResponseList(categoryList []categorymodel.CategoryModel) []categoryresponse.CategoryResponse {
	categoriesResponse := make([]categoryresponse.CategoryResponse, 0, len(categoryList))

	for _, c := range categoryList {
		categoriesResponse = append(categoriesResponse, ToCategoryResponse(c))
	}

	return categoriesResponse
}
