package main

import (
	"net/http"

	"github.com/alireza-akbarzadeh/learn-go/pkg/config"
	"github.com/alireza-akbarzadeh/learn-go/pkg/handlers"
	log "github.com/alireza-akbarzadeh/learn-go/pkg/middleware"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func routes(app *config.AppConfig) http.Handler {
	mux := chi.NewRouter()
	mux.Use(middleware.Recoverer)
	mux.Use(log.Logger())
	mux.Use(NoSurf)
	mux.Use(SessionLoad)

	mux.Get("/", http.HandlerFunc(handlers.Repo.Home))
	mux.Get("/about", http.HandlerFunc(handlers.Repo.About))

	return mux
}
