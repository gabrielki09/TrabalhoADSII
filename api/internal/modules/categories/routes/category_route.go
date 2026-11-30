package categoryroutes

import (
	"net/http"
	"oriental-systems/internal/modules/categories/controller"
	"oriental-systems/internal/modules/categories/repository"
	"oriental-systems/internal/modules/categories/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterCategoriesRoutes(r *http.ServeMux, db *pgxpool.Pool) {
	repo := repository.NewCategoryRepository(db)
	service := services.NewCategorieService(repo)
	controller := controller.NewCategoryController(service)

	r.HandleFunc("GET /categories", controller.GetAll)
	r.HandleFunc("GET /categories/{id}", controller.FindById)
	r.HandleFunc("POST /categories", controller.Create)
	r.HandleFunc("PUT /categories/{id}", controller.Update)
	r.HandleFunc("DELETE /categories/delete/{id}", controller.Delete)
	r.HandleFunc("PATCH /categories/active/{id}", controller.Active)
}
