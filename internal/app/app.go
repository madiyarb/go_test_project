package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type App struct {
	Router http.Handler
}

func New() (*App, error) {
	r := chi.NewRouter()

	container := BuildContainer()

	// routes
	r.Get("/users/{id}", container.UserHandler.GetUser)

	return &App{
		Router: r,
	}, nil
}
