package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func NewRouter(handler *Handler, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(RequestIDMiddleware)
	r.Use(RecoveryMiddleware(logger))

	r.Post("/api/v1/resolve-entity", handler.ResolveEntity)
	r.Get("/health", handler.Health)
	r.Get("/ready", handler.Ready)
	r.Get("/live", handler.Live)
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/swagger/doc.json")))
	return r
}
