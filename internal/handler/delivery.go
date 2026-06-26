package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"service-courier/internal/dto"
	"service-courier/internal/model"
	"service-courier/internal/service"

	"github.com/go-playground/validator/v10"
)

type DeliveryService interface {
	Assign(ctx context.Context, orderID string) (model.DeliveryAssignment, error)
	Unassign(ctx context.Context, orderID string) (model.DeliveryOrderLink, error)
}

type DeliveryHandler struct {
	service  DeliveryService
	validate *validator.Validate
}

func NewDeliveryHandler(service DeliveryService) *DeliveryHandler {
	return &DeliveryHandler{
		service:  service,
		validate: validator.New(),
	}
}

func (h *DeliveryHandler) Assign(w http.ResponseWriter, r *http.Request) {
	var req dto.AssignDeliveryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "validation error", http.StatusBadRequest)
		return
	}

	assignment, err := h.service.Assign(r.Context(), req.OrderID)
	if errors.Is(err, service.ErrNoAvailableCouriers) {
		http.Error(w, "no available couriers", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := dto.AssignDeliveryResponse{
		CourierID:        assignment.CourierID,
		OrderID:          assignment.OrderID,
		TransportType:    assignment.TransportType,
		DeliveryDeadline: assignment.Deadline,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func (h *DeliveryHandler) Unassign(w http.ResponseWriter, r *http.Request) {
	var req dto.UnassignDeliveryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "validation error", http.StatusBadRequest)
		return
	}

	unassignment, err := h.service.Unassign(r.Context(), req.OrderID)
	if errors.Is(err, service.ErrDeliveryNotFound) {
		http.Error(w, "delivery not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := dto.UnassignDeliveryResponse{
		OrderID:   unassignment.OrderID,
		Status:    "unassigned",
		CourierID: unassignment.CourierID,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
