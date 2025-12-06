package rest

import (
	"ecommerce/rest/handler"
	"ecommerce/rest/middleware"
	"net/http"
)

func InitialRoute(mux *http.ServeMux, manager *middleware.Manager) {
	mux.Handle(
		"GET /",
		manager.With(
			http.HandlerFunc(handler.HelloHandler),
		))
	mux.Handle(
		"GET /products",
		manager.With(
			http.HandlerFunc(handler.ProductsHandler),
			middleware.JwtMiddleware,
		))
	mux.Handle(
		"POST /products",
		manager.With(
			http.HandlerFunc(handler.CreateProductHandler),
			middleware.JwtMiddleware,
		))
	mux.Handle(
		"POST /auth/register",
		http.HandlerFunc(handler.RegisterHandler),
	)
	mux.Handle(
		"POST /auth/login",
		http.HandlerFunc(handler.LoginHandler),
	)
	mux.Handle(
		"GET /users",
		http.HandlerFunc(handler.GetUserHandler),
	)
}
