package shoppingcartmapper

import (
	shoppingcartresponse "oriental-systems/internal/http/response/shopping_cart"
	shoppingcartmodel "oriental-systems/models/shopping_cart"
)

func ToShoppingCartItemResponse(i shoppingcartmodel.ShoppingCartItemModel) shoppingcartresponse.ShoppingCartItemResponse {
	return shoppingcartresponse.ShoppingCartItemResponse{
		ID:             i.ID,
		ShoppingCartID: i.ShoppingCartID,
		ProductID:      i.ProductID,
		Price:          i.Price,
		Amount:         i.Amount,
		Freight:        i.Freight,
		Discount:       i.Discount,
		SubTotal:       i.SubTotal,
		Total:          i.Total,
		Status:         i.Status,
		CreatedAt:      i.CreatedAt,
		UpdatedAt:      i.UpdatedAt,
		DeletedAt:      i.DeletedAt,
	}
}

func ToShoppingCartItemListResponse(items []shoppingcartmodel.ShoppingCartItemModel) []shoppingcartresponse.ShoppingCartItemResponse {
	if len(items) == 0 {
		return []shoppingcartresponse.ShoppingCartItemResponse{}
	}

	shoppingCartItemResponse := make([]shoppingcartresponse.ShoppingCartItemResponse, 0, len(items))

	for _, item := range items {
		shoppingCartItemResponse = append(shoppingCartItemResponse, ToShoppingCartItemResponse(item))
	}

	return shoppingCartItemResponse
}

func ToShoppingCartResponse(s shoppingcartmodel.ShoppingCartModel, i []shoppingcartmodel.ShoppingCartItemModel) shoppingcartresponse.ShoppingCartResponse {
	return shoppingcartresponse.ShoppingCartResponse{
		ID:        s.ID,
		UserID:    s.UserID,
		Freight:   s.Freight,
		Discount:  s.Discount,
		SubTotal:  s.SubTotal,
		Total:     s.Total,
		Status:    s.Status,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
		DeletedAt: s.DeletedAt,
		Items:     ToShoppingCartItemListResponse(i),
	}
}
