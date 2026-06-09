package service

import (
	"context"
	"errors"
	"fmt"
	"service-courier/internal/event"
)

const (
	orderEventStatusCreated   = "created"
	orderEventStatusCancelled = "cancelled"
	orderEventStatusCompleted = "completed"
)

var ErrUnsupportedOrderStatus = errors.New("unsupported order status")

type OrderEventAction interface {
	Handle(ctx context.Context, orderEvent event.OrderEvent) error
}

type OrderEventActionFactory struct {
	delivery OrderDeliveryService
}

func NewOrderEventActionFactory(delivery OrderDeliveryService) *OrderEventActionFactory {
	return &OrderEventActionFactory{delivery: delivery}
}

func (f *OrderEventActionFactory) Action(status string) (OrderEventAction, error) {
	switch status {
	case orderEventStatusCreated:
		return &assignOrderAction{delivery: f.delivery}, nil
	case orderEventStatusCancelled:
		return &unassignOrderAction{delivery: f.delivery}, nil
	case orderEventStatusCompleted:
		return &completeOrderAction{delivery: f.delivery}, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedOrderStatus, status)
	}
}

type assignOrderAction struct {
	delivery OrderDeliveryService
}

func (a *assignOrderAction) Handle(ctx context.Context, orderEvent event.OrderEvent) error {
	_, err := a.delivery.Assign(ctx, orderEvent.OrderID)
	return err
}

type unassignOrderAction struct {
	delivery OrderDeliveryService
}

func (a *unassignOrderAction) Handle(ctx context.Context, orderEvent event.OrderEvent) error {
	_, err := a.delivery.Unassign(ctx, orderEvent.OrderID)
	if errors.Is(err, ErrDeliveryNotFound) {
		return nil
	}
	return err
}

type completeOrderAction struct {
	delivery OrderDeliveryService
}

func (a *completeOrderAction) Handle(ctx context.Context, orderEvent event.OrderEvent) error {
	_, err := a.delivery.Complete(ctx, orderEvent.OrderID)
	if errors.Is(err, ErrDeliveryNotFound) {
		return nil
	}
	return err
}
