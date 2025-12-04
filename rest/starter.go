package rest

import (
	"ecommerce/config"
	"ecommerce/rest/middleware"
	"fmt"
	"net/http"
)

func Start() {
	mux := http.NewServeMux()
	manager := middleware.NewManager()
	manager.Use(
		middleware.Logger,
		middleware.AuthMiddleware,
	)

	InitialRoute(mux, manager)

	globalHandler := middleware.PrefixRoutes(mux)
	port := config.GetEnv().PORT
	fmt.Println("Server is running on port", port)
	http.ListenAndServe(port, globalHandler)
}
