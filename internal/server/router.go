package server

import (
	"net/http"
	"service-courier/internal/handler"

	"github.com/go-chi/chi/v5"
)

func NewRouter(courierHandler *handler.CourierHandler, deliveryHandler *handler.DeliveryHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/ping", handler.Ping)
	r.Head("/healthcheck", handler.Healthcheck)

	r.Get("/courier/{id}", courierHandler.GetByID)
	r.Get("/couriers", courierHandler.GetAllCouriers)
	r.Post("/courier", courierHandler.CreateCourier)
	r.Put("/courier", courierHandler.UpdateCourier)

	r.Post("/delivery/assign", deliveryHandler.Assign)
	r.Post("/delivery/unassign", deliveryHandler.Unassign)
	return r
}
