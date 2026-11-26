package api

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/Parachurami/internals/answer"
	"github.com/Parachurami/internals/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	db     *sql.DB
	config config
}

func NewApplication(config config, db *sql.DB) *application {
	return &application{
		config: config,
		db:     db,
	}
}

func (app *application) Mount() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Route("/api", func(r chi.Router) {
		store := store.NewStore(app.db)
		service := answer.NewService(store)
		handler := answer.NewHandler(service)
		r.Post("/submit", handler.SubmitQuestion)
	})

	return router
}

func (app *application) Run(h http.Handler) error {
	srv := &http.Server{
		Addr:    app.config.Address,
		Handler: h,
	}
	log.Printf("Server running on %v", app.config.Address)
	return srv.ListenAndServe()
}

type config struct {
	Address string
}

func NewConfig(addr string) config {
	return config{
		Address: addr,
	}
}
