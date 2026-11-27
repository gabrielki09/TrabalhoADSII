package routes

import (
	"fmt"
	"net/http"
	"oriental-systems/internal/config"
	"oriental-systems/internal/helpers/response"
	"oriental-systems/internal/logger"
	attributedefinitionroutes "oriental-systems/internal/modules/attribute_definitions/routes"
	categoryroutes "oriental-systems/internal/modules/categories/routes"
	productroutes "oriental-systems/internal/modules/products/routes"
	shoppingcartroutes "oriental-systems/internal/modules/shopping_cart/routes"
	"oriental-systems/internal/routes/cors"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StartServer(db *pgxpool.Pool, apiConfig *config.ApiConfig) {
	rootMux := http.NewServeMux()
	publicMux := http.NewServeMux()

	rootMux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
			"Api on",
			map[string]any{},
		))
	})

	productroutes.RegisterProductsRoutes(publicMux, db)
	categoryroutes.RegisterCategoriesRoutes(publicMux, db)
	attributedefinitionroutes.RegisterAttributeDefinitionsRoutes(publicMux, db)
	shoppingcartroutes.RegisterShoppingCartRoutes(publicMux, db)

	rootMux.Handle("/api/", http.StripPrefix("/api", publicMux))

	handlerWithCORS := cors.WithCORS(rootMux)

	logger.Info(fmt.Sprintf("Servidor rodando em http://localhost:%s/api", apiConfig.Port))

	if err := http.ListenAndServe(":"+apiConfig.Port, handlerWithCORS); err != nil {
		logger.Error("Erro ao iniciar o servidor:", err)
	}
}
