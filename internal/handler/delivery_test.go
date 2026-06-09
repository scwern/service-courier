package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"service-courier/internal/dto"
	"service-courier/internal/model"
	"service-courier/internal/service"
	"strings"
	"testing"
	"time"
)

type deliveryServiceMock struct {
	assignFunc   func(ctx context.Context, orderID string) (model.DeliveryAssignment, error)
	unassignFunc func(ctx context.Context, orderID string) (model.DeliveryOrderLink, error)
}

func (m *deliveryServiceMock) Assign(ctx context.Context, orderID string) (model.DeliveryAssignment, error) {
	if m.assignFunc == nil {
		panic("unexpected Assign call")
	}

	return m.assignFunc(ctx, orderID)
}

func (m *deliveryServiceMock) Unassign(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
	if m.unassignFunc == nil {
		panic("unexpected Unassign call")
	}

	return m.unassignFunc(ctx, orderID)
}

func TestDeliveryHandler_AssignSuccess(t *testing.T) {
	deadline := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	service := &deliveryServiceMock{
		assignFunc: func(ctx context.Context, orderID string) (model.DeliveryAssignment, error) {
			if orderID != "order-1" {
				t.Fatalf("expected order id %q, got %q", "order-1", orderID)
			}

			return model.DeliveryAssignment{
				CourierID:     10,
				OrderID:       orderID,
				TransportType: "scooter",
				Deadline:      deadline,
			}, nil
		},
	}

	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/assign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Assign(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp dto.AssignDeliveryResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.CourierID != 10 {
		t.Fatalf("expected courier id %d, got %d", 10, resp.CourierID)
	}

	if resp.OrderID != "order-1" {
		t.Fatalf("expected order id %q, got %q", "order-1", resp.OrderID)
	}

	if resp.TransportType != "scooter" {
		t.Fatalf("expected transport type %q, got %q", "scooter", resp.TransportType)
	}

	if !resp.DeliveryDeadline.Equal(deadline) {
		t.Fatalf("expected deadline %v, got %v", deadline, resp.DeliveryDeadline)
	}
}

func TestDeliveryHandler_UnassignSuccess(t *testing.T) {
	service := &deliveryServiceMock{
		unassignFunc: func(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
			if orderID != "order-1" {
				t.Fatalf("expected order id %q, got %q", "order-1", orderID)
			}

			return model.DeliveryOrderLink{
				CourierID: 10,
				OrderID:   orderID,
			}, nil
		},
	}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/unassign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Unassign(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var resp dto.UnassignDeliveryResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.CourierID != 10 {
		t.Fatalf("expected courier id %d, got %d", 10, resp.CourierID)
	}

	if resp.OrderID != "order-1" {
		t.Fatalf("expected order id %q, got %q", "order-1", resp.OrderID)
	}

	if resp.Status != "unassigned" {
		t.Fatalf("expected status %q, got %q", "unassigned", resp.Status)
	}
}

func TestDeliveryHandler_AssignInvalidJSON(t *testing.T) {
	service := &deliveryServiceMock{}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/assign",
		strings.NewReader(`{invalid-json`),
	)
	rec := httptest.NewRecorder()

	handler.Assign(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeliveryHandler_AssignValidationError(t *testing.T) {
	service := &deliveryServiceMock{}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/assign",
		strings.NewReader(`{}`),
	)
	rec := httptest.NewRecorder()

	handler.Assign(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeliveryHandler_AssignNoAvailableCouriers(t *testing.T) {
	service := &deliveryServiceMock{
		assignFunc: func(ctx context.Context, orderID string) (model.DeliveryAssignment, error) {
			return model.DeliveryAssignment{}, service.ErrNoAvailableCouriers
		},
	}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/assign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Assign(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestDeliveryHandler_AssignServiceError(t *testing.T) {
	service := &deliveryServiceMock{
		assignFunc: func(ctx context.Context, orderID string) (model.DeliveryAssignment, error) {
			return model.DeliveryAssignment{}, errors.New("service error")
		},
	}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/assign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Assign(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

func TestDeliveryHandler_UnassignInvalidJSON(t *testing.T) {
	service := &deliveryServiceMock{}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/unassign",
		strings.NewReader(`{invalid-json`),
	)
	rec := httptest.NewRecorder()

	handler.Unassign(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeliveryHandler_UnassignValidationError(t *testing.T) {
	service := &deliveryServiceMock{}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/unassign",
		strings.NewReader(`{}`),
	)
	rec := httptest.NewRecorder()

	handler.Unassign(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestDeliveryHandler_UnassignNotFound(t *testing.T) {
	service := &deliveryServiceMock{
		unassignFunc: func(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
			return model.DeliveryOrderLink{}, service.ErrDeliveryNotFound
		},
	}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/unassign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Unassign(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestDeliveryHandler_UnassignServiceError(t *testing.T) {
	service := &deliveryServiceMock{
		unassignFunc: func(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
			return model.DeliveryOrderLink{}, errors.New("service error")
		},
	}
	handler := NewDeliveryHandler(service)

	req := httptest.NewRequest(
		http.MethodPost,
		"/delivery/unassign",
		strings.NewReader(`{"order_id":"order-1"}`),
	)
	rec := httptest.NewRecorder()

	handler.Unassign(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
