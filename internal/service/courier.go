package service

import (
	"context"
	"service-courier/internal/model"
)

type CourierRepository interface {
	GetByID(ctx context.Context, id int64) (model.Courier, error)
	GetAllCouriers(ctx context.Context) ([]model.Courier, error)
	CreateCourier(ctx context.Context, courier model.Courier) (model.Courier, error)
	UpdateCourier(ctx context.Context, courier model.UpdateCourier) (model.Courier, error)
}

type CourierService struct {
	repo CourierRepository
}

func NewCourierService(repo CourierRepository) *CourierService {
	return &CourierService{repo: repo}
}

func (s *CourierService) GetByID(ctx context.Context, id int64) (model.Courier, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CourierService) GetAllCouriers(ctx context.Context) ([]model.Courier, error) {
	return s.repo.GetAllCouriers(ctx)
}

func (s *CourierService) CreateCourier(ctx context.Context, courier model.Courier) (model.Courier, error) {
	if courier.TransportType == "" {
		courier.TransportType = "on_foot"
	}

	return s.repo.CreateCourier(ctx, courier)
}

func (s *CourierService) UpdateCourier(ctx context.Context, courier model.UpdateCourier) (model.Courier, error) {
	return s.repo.UpdateCourier(ctx, courier)
}
