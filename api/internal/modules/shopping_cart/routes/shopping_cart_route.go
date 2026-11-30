package shoppingcartroutes

import (
	"net/http"
	paymentrepository "oriental-systems/internal/modules/payment_shopping_cart/repository"
	productsrepository "oriental-systems/internal/modules/products/repository"
	"oriental-systems/internal/modules/shopping_cart/controller"
	"oriental-systems/internal/modules/shopping_cart/repository"
	shoppingcartitemrepository "oriental-systems/internal/modules/shopping_cart/repository/shopping_cart_item_repository"
	"oriental-systems/internal/modules/shopping_cart/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterShoppingCartRoutes(r *http.ServeMux, db *pgxpool.Pool) {
	service := services.NewShoppingCartService(
		db,
		repository.NewShoppingCartRepository(db),
		productsrepository.NewProductRepository(db),
		shoppingcartitemrepository.NewShoppingCartItemRepository(db),
		paymentrepository.NewPaymentRepository(db),
	)

	controller := controller.NewShoppingCartController(service)

	r.HandleFunc("POST /shopping-cart", controller.Create)
	r.HandleFunc("PUT /pay/shopping-cart", controller.PayShoppingCart)
}
