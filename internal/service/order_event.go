package service

import (
	"context"
	"service-courier/internal/event"
	"service-courier/internal/model"
)

type OrderDeliveryService interface {
	Assign(ctx context.Context, orderID string) (model.DeliveryAssignment, error)
	Unassign(ctx context.Context, orderID string) (model.DeliveryOrderLink, error)
	Complete(ctx context.Context, orderID string) (model.DeliveryOrderLink, error)
}

type OrderEventService struct {
	actionFactory *OrderEventActionFactory
}

func NewOrderEventService(delivery OrderDeliveryService) *OrderEventService {
	return &OrderEventService{
		actionFactory: NewOrderEventActionFactory(delivery),
	}
}

func (s *OrderEventService) Handle(ctx context.Context, orderEvent event.OrderEvent) error {
	action, err := s.actionFactory.Action(orderEvent.Status)
	if err != nil {
		return err
	}

	return action.Handle(ctx, orderEvent)
}
