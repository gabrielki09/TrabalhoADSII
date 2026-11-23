package productroutes

import (
	"net/http"
	categoryRepository "oriental-systems/internal/modules/categories/repository"
	"oriental-systems/internal/modules/products/controller"
	productRepository "oriental-systems/internal/modules/products/repository"
	"oriental-systems/internal/modules/products/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterProductsRoutes(r *http.ServeMux, db *pgxpool.Pool) {
	repo := productRepository.NewProductRepository(db)
	service := services.NewProductService(repo, categoryRepository.NewCategoryRepository(db), db)
	controller := controller.NewProductController(service)

	r.HandleFunc("GET /products", controller.GetAll)
	r.HandleFunc("GET /products/{id}", controller.FindById)
	r.HandleFunc("POST /products", controller.Create)
	r.HandleFunc("PUT /products/{id}", controller.Update)
	r.HandleFunc("DELETE /products/delete/{id}", controller.Delete)
	r.HandleFunc("PATCH /products/active/{id}", controller.Active)
}
