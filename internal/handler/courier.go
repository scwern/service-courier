package handler

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"service-courier/internal/dto"
	"service-courier/internal/model"
	"service-courier/internal/repository"
	"strconv"
)

type CourierHandler struct {
	repo     *repository.CourierRepository
	validate *validator.Validate
}

func NewCourierHandler(repo *repository.CourierRepository) *CourierHandler {
	return &CourierHandler{repo: repo, validate: validator.New()}
}

func (h *CourierHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		http.Error(w, "invalid courier id", http.StatusBadRequest)
		return
	}

	courier, err := h.repo.GetByID(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "courier not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courier)
}

func (h *CourierHandler) GetAllCouriers(w http.ResponseWriter, r *http.Request) {
	couriers, err := h.repo.GetAllCouriers(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(couriers)
}

func (h *CourierHandler) CreateCourier(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCourierRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "validation error", http.StatusBadRequest)
		return
	}

	courier := model.Courier{
		Name:   req.Name,
		Phone:  req.Phone,
		Status: req.Status,
	}

	createdCourier, err := h.repo.CreateCourier(r.Context(), courier)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "courier with this phone already exists", http.StatusConflict)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdCourier)
}

func (h *CourierHandler) UpdateCourier(w http.ResponseWriter, r *http.Request) {
	var req dto.UpdateCourierRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, "validation error", http.StatusBadRequest)
		return
	}

	update := model.UpdateCourier{
		ID:     req.ID,
		Name:   req.Name,
		Phone:  req.Phone,
		Status: req.Status,
	}

	updatedCourier, err := h.repo.UpdateCourier(r.Context(), update)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "courier not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedCourier)

}
