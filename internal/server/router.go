package server

import (
	"net/http"
	"service-courier/internal/handler"

	"github.com/go-chi/chi/v5"
)

func NewRouter(courierHandler *handler.CourierHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/courier/{id}", courierHandler.GetByID)
	r.Get("/couriers", courierHandler.GetAllCouriers)
	r.Get("/ping", handler.Ping)
	r.Head("/healthcheck", handler.Healthcheck)
	r.Post("/courier", courierHandler.CreateCourier)
	r.Put("/courier", courierHandler.UpdateCourier)

	return r
}
