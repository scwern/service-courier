package server

import (
	"net/http"

	"service-courier/internal/handler"

	"github.com/go-chi/chi/v5"
)

func NewHealthRouter() http.Handler {
	r := chi.NewRouter()

	r.Get("/ping", handler.Ping)
	r.Head("/healthcheck", handler.Healthcheck)

	return r
}
