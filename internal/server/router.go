package server

import (
	"net/http"

	"service-courier/internal/handler"
	"service-courier/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func NewRouter(courierHandler *handler.CourierHandler, deliveryHandler *handler.DeliveryHandler) http.Handler {
	r := chi.NewRouter()

	rateLimiter := middleware.NewRateLimiter(5, 5)

	r.Use(middleware.Observability)
	r.Use(rateLimiter.Middleware)

	registerAPIRoutes(r, courierHandler, deliveryHandler)

	return r
}

func registerAPIRoutes(r chi.Router, courierHandler *handler.CourierHandler, deliveryHandler *handler.DeliveryHandler) {
	r.Get("/courier/{id}", courierHandler.GetByID)
	r.Get("/couriers", courierHandler.GetAllCouriers)
	r.Post("/courier", courierHandler.CreateCourier)
	r.Put("/courier", courierHandler.UpdateCourier)

	r.Post("/delivery/assign", deliveryHandler.Assign)
	r.Post("/delivery/unassign", deliveryHandler.Unassign)
}
