package routes

import (
	"github.com/SantiagoQP23/my-vocabulary-backend/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func SetupRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Route("/api/decks", func(r chi.Router) {
		r.Get("/", handlers.GetDecks)
		r.Post("/", handlers.CreateDeck)
	})

	return r
}
