package service

import (
	"fmt"
	"time"
)

type DeliveryTimeFactory struct {
}

func NewDeliveryTimeFactory() *DeliveryTimeFactory {
	return &DeliveryTimeFactory{}
}

func (f *DeliveryTimeFactory) Deadline(transportType string, now time.Time) (time.Time, error) {
	switch transportType {
	case "on_foot":
		return now.Add(30 * time.Minute), nil
	case "scooter":
		return now.Add(15 * time.Minute), nil
	case "car":
		return now.Add(5 * time.Minute), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported transport type: %s", transportType)
	}
}
