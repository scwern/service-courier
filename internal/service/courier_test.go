package service

import (
	"context"
	"service-courier/internal/model"
	"testing"
)

type courierRepositoryMock struct {
	createCourierFunc func(ctx context.Context, courier model.Courier) (model.Courier, error)
}

func (m *courierRepositoryMock) GetByID(ctx context.Context, id int64) (model.Courier, error) {
	panic("not implemented")
}

func (m *courierRepositoryMock) GetAllCouriers(ctx context.Context) ([]model.Courier, error) {
	panic("not implemented")
}

func (m *courierRepositoryMock) CreateCourier(ctx context.Context, courier model.Courier) (model.Courier, error) {
	return m.createCourierFunc(ctx, courier)
}

func (m *courierRepositoryMock) UpdateCourier(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
	panic("not implemented")
}

func TestCourierService_CreateCourier_DefaultTransportType(t *testing.T) {
	repo := &courierRepositoryMock{
		createCourierFunc: func(ctx context.Context, courier model.Courier) (model.Courier, error) {
			if courier.TransportType != "on_foot" {
				t.Fatalf("expected transport type %q, got %q", "on_foot", courier.TransportType)
			}

			return courier, nil
		},
	}

	service := NewCourierService(repo)

	courier := model.Courier{
		Name:   "Anton",
		Phone:  "+37444111222",
		Status: "available",
	}

	created, err := service.CreateCourier(context.Background(), courier)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if created.TransportType != "on_foot" {
		t.Fatalf("expected created courier transport type %q, got %q", "on_foot", created.TransportType)
	}
}
