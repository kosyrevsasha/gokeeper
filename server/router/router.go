// Package router wires HTTP routes and middleware for the GoKeeper server.
package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"kosyrevsasha/gokeeper/server/config"
	"kosyrevsasha/gokeeper/server/handlers"
	"kosyrevsasha/gokeeper/server/middlewarex"
)

// NewRouter returns a configured chi.Router with all routes and middleware attached.
func NewRouter(db *pgxpool.Pool, cfg config.Auth) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/healthz", handlers.HealthCheck)

	r.Post("/register", handlers.Register(db))
	r.Post("/login", handlers.Login(db, cfg))
	r.Post("/logout", handlers.Logout(db, cfg))
	r.Post("/token/refresh", handlers.Refresh(db, cfg))

	r.Group(func(pr chi.Router) {
		pr.Use(middlewarex.JWTAuth(cfg)) // enable middleware
		pr.Get("/me", handlers.Me())
		pr.Post("/items", handlers.CreateItem(db))
		pr.Get("/items", handlers.ListItems(db))
		pr.Get("/items/{id}", handlers.GetItem(db))
		pr.Delete("/items/{id}", handlers.DeleteItem(db))
		pr.Put("/items/{id}", handlers.UpdateItem(db))
	})

	return r
}
