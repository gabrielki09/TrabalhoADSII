package attributedefinitionroutes

import (
	"net/http"
	"oriental-systems/internal/modules/attribute_definitions/controller"
	"oriental-systems/internal/modules/attribute_definitions/repository"
	"oriental-systems/internal/modules/attribute_definitions/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterAttributeDefinitionsRoutes(r *http.ServeMux, db *pgxpool.Pool) {
	repo := repository.NewAttributeDefinitionRepository(db)
	service := services.NewAttributeDefinitionService(repo)
	controller := controller.NewAttributeDefinitionController(service)

	r.HandleFunc("GET /attribute-definitions", controller.GetAll)
	r.HandleFunc("GET /attribute-definitions/{id}", controller.FindById)
	r.HandleFunc("POST /attribute-definitions", controller.Create)
	r.HandleFunc("PUT /attribute-definitions/{id}", controller.Update)
	r.HandleFunc("DELETE /attribute-definitions/delete/{id}", controller.Delete)
	r.HandleFunc("PATCH /attribute-definitions/active/{id}", controller.Active)
}
