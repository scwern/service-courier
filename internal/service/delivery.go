package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"service-courier/internal/model"
)

var (
	ErrNoAvailableCouriers = errors.New("no available couriers")
	ErrDeliveryNotFound    = errors.New("delivery not found")
)

type DeliveryRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	FindDeliveryAssignmentByOrderID(ctx context.Context, tx pgx.Tx, orderID string) (model.DeliveryAssignment, error)
	TakeAvailableCourier(ctx context.Context, tx pgx.Tx) (model.AssignedCourier, error)
	CreateDelivery(ctx context.Context, tx pgx.Tx, courierID int64, orderID string, deadline time.Time) (model.DeliveryAssignment, error)
	FindDeliveryForUpdate(ctx context.Context, tx pgx.Tx, orderID string) (model.DeliveryOrderLink, error)
	DeleteDelivery(ctx context.Context, tx pgx.Tx, orderID string) error
	MarkCourierAvailable(ctx context.Context, tx pgx.Tx, courierID int64) error
	ReleaseExpiredDeliveries(ctx context.Context) (int64, error)
	LockOrder(ctx context.Context, tx pgx.Tx, orderID string) error
}

type DeadlineFactory interface {
	Deadline(transportType string, now time.Time) (time.Time, error)
}

type DeliveryService struct {
	repo    DeliveryRepository
	factory DeadlineFactory
}

func NewDeliveryService(repo DeliveryRepository, factory DeadlineFactory) *DeliveryService {
	return &DeliveryService{
		repo:    repo,
		factory: factory,
	}
}

func (s *DeliveryService) Assign(ctx context.Context, orderID string) (model.DeliveryAssignment, error) {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return model.DeliveryAssignment{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := s.repo.LockOrder(ctx, tx, orderID); err != nil {
		return model.DeliveryAssignment{}, err
	}

	existingAssignment, err := s.repo.FindDeliveryAssignmentByOrderID(ctx, tx, orderID)
	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return model.DeliveryAssignment{}, err
		}

		return existingAssignment, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return model.DeliveryAssignment{}, err
	}

	courier, err := s.repo.TakeAvailableCourier(ctx, tx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.DeliveryAssignment{}, ErrNoAvailableCouriers
		}

		return model.DeliveryAssignment{}, err
	}

	deadline, err := s.factory.Deadline(courier.TransportType, time.Now())
	if err != nil {
		return model.DeliveryAssignment{}, err
	}

	assignment, err := s.repo.CreateDelivery(ctx, tx, courier.ID, orderID, deadline)
	if err != nil {
		return model.DeliveryAssignment{}, err
	}

	assignment.TransportType = courier.TransportType
	if err := tx.Commit(ctx); err != nil {
		return model.DeliveryAssignment{}, err
	}

	return assignment, nil
}

func (s *DeliveryService) Unassign(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return model.DeliveryOrderLink{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	unassignment, err := s.repo.FindDeliveryForUpdate(ctx, tx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.DeliveryOrderLink{}, ErrDeliveryNotFound
		}

		return model.DeliveryOrderLink{}, err
	}

	if err := s.repo.DeleteDelivery(ctx, tx, orderID); err != nil {
		return model.DeliveryOrderLink{}, err
	}

	if err := s.repo.MarkCourierAvailable(ctx, tx, unassignment.CourierID); err != nil {
		return model.DeliveryOrderLink{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.DeliveryOrderLink{}, err
	}

	return unassignment, nil
}

func (s *DeliveryService) ReleaseExpiredDeliveries(ctx context.Context) (int64, error) {
	return s.repo.ReleaseExpiredDeliveries(ctx)
}

func (s *DeliveryService) Complete(ctx context.Context, orderID string) (model.DeliveryOrderLink, error) {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return model.DeliveryOrderLink{}, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	link, err := s.repo.FindDeliveryForUpdate(ctx, tx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.DeliveryOrderLink{}, ErrDeliveryNotFound
		}

		return model.DeliveryOrderLink{}, err
	}

	if err := s.repo.MarkCourierAvailable(ctx, tx, link.CourierID); err != nil {
		return model.DeliveryOrderLink{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.DeliveryOrderLink{}, err
	}

	return link, nil
}
