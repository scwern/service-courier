package service

import (
	"context"
	"log"
	"service-courier/internal/model"
	"time"
)

const orderStatusCreated = "created"

type OrderGateway interface {
	GetOrders(ctx context.Context, from time.Time) ([]model.Order, error)
	GetOrder(ctx context.Context, orderID string) (model.Order, error)
}

type DeliveryAssigner interface {
	Assign(ctx context.Context, orderID string) (model.DeliveryAssignment, error)
}

type OrderSyncService struct {
	gateway  OrderGateway
	delivery DeliveryAssigner
	cursor   time.Time
}

func NewOrderSyncService(gateway OrderGateway, delivery DeliveryAssigner, initialCursor time.Time) *OrderSyncService {
	return &OrderSyncService{
		gateway:  gateway,
		delivery: delivery,
		cursor:   initialCursor,
	}
}

func (s *OrderSyncService) SyncNewOrders(ctx context.Context) error {
	orders, err := s.gateway.GetOrders(ctx, s.cursor)
	if err != nil {
		return err
	}

	newCursor := s.cursor

	for _, order := range orders {
		if order.CreatedAt.After(newCursor) {
			newCursor = order.CreatedAt
		}

		if order.Status != orderStatusCreated {
			continue
		}

		_, err := s.delivery.Assign(ctx, order.OrderID)
		if err != nil {
			log.Printf("assign order %s error: %v", order.OrderID, err)
			continue
		}

		log.Printf("assigned courier to order: %s", order.OrderID)
	}

	s.cursor = newCursor

	if !s.cursor.IsZero() {
		log.Printf("order sync cursor updated: %s", s.cursor.UTC().Format(time.RFC3339Nano))
	}

	return nil
}
