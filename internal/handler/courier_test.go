package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"service-courier/internal/model"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type courierServiceMock struct {
	getByIDFunc        func(ctx context.Context, id int64) (model.Courier, error)
	getAllCouriersFunc func(ctx context.Context) ([]model.Courier, error)
	createCourierFunc  func(ctx context.Context, courier model.Courier) (model.Courier, error)
	updateCourierFunc  func(ctx context.Context, courier model.UpdateCourier) (model.Courier, error)
}

func (m *courierServiceMock) GetByID(ctx context.Context, id int64) (model.Courier, error) {
	if m.getByIDFunc == nil {
		panic("unexpected GetByID call")
	}

	return m.getByIDFunc(ctx, id)
}

func (m *courierServiceMock) GetAllCouriers(ctx context.Context) ([]model.Courier, error) {
	if m.getAllCouriersFunc == nil {
		panic("unexpected GetAllCouriers call")
	}

	return m.getAllCouriersFunc(ctx)
}

func (m *courierServiceMock) CreateCourier(ctx context.Context, courier model.Courier) (model.Courier, error) {
	if m.createCourierFunc == nil {
		panic("unexpected CreateCourier call")
	}

	return m.createCourierFunc(ctx, courier)
}

func (m *courierServiceMock) UpdateCourier(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
	if m.updateCourierFunc == nil {
		panic("unexpected UpdateCourier call")
	}

	return m.updateCourierFunc(ctx, courier)
}

func newCourierGetByIDRequest(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/courier/"+id, nil)

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", id)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}

func TestCourierHandler_GetByIDSuccess(t *testing.T) {
	service := &courierServiceMock{
		getByIDFunc: func(ctx context.Context, id int64) (model.Courier, error) {
			if id != 10 {
				t.Fatalf("expected id %d, got %d", 10, id)
			}

			return model.Courier{
				ID:            id,
				Name:          "Anton",
				Phone:         "+37444111222",
				Status:        "available",
				TransportType: "scooter",
			}, nil
		},
	}
	handler := NewCourierHandler(service)

	req := newCourierGetByIDRequest("10")
	rec := httptest.NewRecorder()

	handler.GetByID(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp model.Courier
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.ID != 10 {
		t.Fatalf("expected id %d, got %d", 10, resp.ID)
	}

	if resp.Name != "Anton" {
		t.Fatalf("expected name %q, got %q", "Anton", resp.Name)
	}

	if resp.TransportType != "scooter" {
		t.Fatalf("expected transport type %q, got %q", "scooter", resp.TransportType)
	}
}

func TestCourierHandler_GetByIDInvalidID(t *testing.T) {
	service := &courierServiceMock{}
	handler := NewCourierHandler(service)

	req := newCourierGetByIDRequest("abc")
	rec := httptest.NewRecorder()

	handler.GetByID(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCourierHandler_GetByIDNotFound(t *testing.T) {
	service := &courierServiceMock{
		getByIDFunc: func(ctx context.Context, id int64) (model.Courier, error) {
			return model.Courier{}, pgx.ErrNoRows
		},
	}
	handler := NewCourierHandler(service)

	req := newCourierGetByIDRequest("10")
	rec := httptest.NewRecorder()

	handler.GetByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCourierHandler_GetByIDServiceError(t *testing.T) {
	service := &courierServiceMock{
		getByIDFunc: func(ctx context.Context, id int64) (model.Courier, error) {
			return model.Courier{}, errors.New("service error")
		},
	}
	handler := NewCourierHandler(service)

	req := newCourierGetByIDRequest("10")
	rec := httptest.NewRecorder()

	handler.GetByID(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestCourierHandler_GetAllCouriersSuccess(t *testing.T) {
	service := &courierServiceMock{
		getAllCouriersFunc: func(ctx context.Context) ([]model.Courier, error) {
			return []model.Courier{
				{
					ID:            1,
					Name:          "Anton",
					Phone:         "+37444111222",
					Status:        "available",
					TransportType: "scooter",
				},
				{
					ID:            2,
					Name:          "Olga",
					Phone:         "+37444111223",
					Status:        "busy",
					TransportType: "car",
				},
			}, nil
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	rec := httptest.NewRecorder()

	handler.GetAllCouriers(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp []model.Courier
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(resp) != 2 {
		t.Fatalf("expected couriers count %d, got %d", 2, len(resp))
	}

	if resp[0].Name != "Anton" {
		t.Fatalf("expected first courier name %q, got %q", "Anton", resp[0].Name)
	}

	if resp[1].TransportType != "car" {
		t.Fatalf("expected second courier transport type %q, got %q", "car", resp[1].TransportType)
	}
}

func TestCourierHandler_GetAllCouriersServiceError(t *testing.T) {
	service := &courierServiceMock{
		getAllCouriersFunc: func(ctx context.Context) ([]model.Courier, error) {
			return nil, errors.New("service error")
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
	rec := httptest.NewRecorder()

	handler.GetAllCouriers(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestCourierHandler_CreateCourierSuccess(t *testing.T) {
	service := &courierServiceMock{
		createCourierFunc: func(ctx context.Context, courier model.Courier) (model.Courier, error) {
			if courier.Name != "Anton" {
				t.Fatalf("expected name %q, got %q", "Anton", courier.Name)
			}

			if courier.TransportType != "scooter" {
				t.Fatalf("expected transport type %q, got %q", "scooter", courier.TransportType)
			}

			courier.ID = 1
			return courier, nil
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/courier",
		strings.NewReader(`{"name":"Anton","phone":"+37444111222","status":"available","transport_type":"scooter"}`),
	)
	rec := httptest.NewRecorder()

	handler.CreateCourier(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	var resp model.Courier
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.ID != 1 {
		t.Fatalf("expected id %d, got %d", 1, resp.ID)
	}

	if resp.Name != "Anton" {
		t.Fatalf("expected name %q, got %q", "Anton", resp.Name)
	}
}

func TestCourierHandler_CreateCourierInvalidJSON(t *testing.T) {
	service := &courierServiceMock{}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/courier",
		strings.NewReader(`{invalid-json`),
	)
	rec := httptest.NewRecorder()

	handler.CreateCourier(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCourierHandler_CreateCourierValidationError(t *testing.T) {
	service := &courierServiceMock{}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/courier",
		strings.NewReader(`{"name":"","phone":"invalid","status":"available"}`),
	)
	rec := httptest.NewRecorder()

	handler.CreateCourier(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCourierHandler_CreateCourierDuplicatePhone(t *testing.T) {
	service := &courierServiceMock{
		createCourierFunc: func(ctx context.Context, courier model.Courier) (model.Courier, error) {
			return model.Courier{}, &pgconn.PgError{Code: "23505"}
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/courier",
		strings.NewReader(`{"name":"Anton","phone":"+37444111222","status":"available","transport_type":"scooter"}`),
	)
	rec := httptest.NewRecorder()

	handler.CreateCourier(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestCourierHandler_UpdateCourierSuccess(t *testing.T) {
	name := "Anton Updated"
	status := "paused"

	service := &courierServiceMock{
		updateCourierFunc: func(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
			if courier.ID != 1 {
				t.Fatalf("expected id %d, got %d", 1, courier.ID)
			}

			if courier.Name == nil || *courier.Name != name {
				t.Fatalf("expected name %q, got %v", name, courier.Name)
			}

			if courier.Status == nil || *courier.Status != status {
				t.Fatalf("expected status %q, got %v", status, courier.Status)
			}

			return model.Courier{
				ID:            courier.ID,
				Name:          name,
				Phone:         "+37444111222",
				Status:        status,
				TransportType: "scooter",
			}, nil
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPut,
		"/courier",
		strings.NewReader(`{"id":1,"name":"Anton Updated","status":"paused"}`),
	)
	rec := httptest.NewRecorder()

	handler.UpdateCourier(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp model.Courier
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Name != name {
		t.Fatalf("expected name %q, got %q", name, resp.Name)
	}

	if resp.Status != status {
		t.Fatalf("expected status %q, got %q", status, resp.Status)
	}
}

func TestCourierHandler_UpdateCourierInvalidJSON(t *testing.T) {
	service := &courierServiceMock{}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPut,
		"/courier",
		strings.NewReader(`{invalid-json`),
	)
	rec := httptest.NewRecorder()

	handler.UpdateCourier(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCourierHandler_UpdateCourierValidationError(t *testing.T) {
	service := &courierServiceMock{}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPut,
		"/courier",
		strings.NewReader(`{"id":0,"status":"wrong-status"}`),
	)
	rec := httptest.NewRecorder()

	handler.UpdateCourier(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCourierHandler_UpdateCourierNotFound(t *testing.T) {
	service := &courierServiceMock{
		updateCourierFunc: func(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
			return model.Courier{}, pgx.ErrNoRows
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPut,
		"/courier",
		strings.NewReader(`{"id":1,"status":"paused"}`),
	)
	rec := httptest.NewRecorder()

	handler.UpdateCourier(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestCourierHandler_UpdateCourierServiceError(t *testing.T) {
	service := &courierServiceMock{
		updateCourierFunc: func(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
			return model.Courier{}, errors.New("service error")
		},
	}
	handler := NewCourierHandler(service)

	req := httptest.NewRequest(
		http.MethodPut,
		"/courier",
		strings.NewReader(`{"id":1,"status":"paused"}`),
	)
	rec := httptest.NewRecorder()

	handler.UpdateCourier(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
