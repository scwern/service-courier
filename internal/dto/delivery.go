package dto

import "time"

type AssignDeliveryRequest struct {
	OrderID string `json:"order_id" validate:"required"`
}

type AssignDeliveryResponse struct {
	CourierID        int64     `json:"courier_id"`
	OrderID          string    `json:"order_id"`
	TransportType    string    `json:"transport_type"`
	DeliveryDeadline time.Time `json:"delivery_deadline"`
}

type UnassignDeliveryRequest struct {
	OrderID string `json:"order_id" validate:"required"`
}

type UnassignDeliveryResponse struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CourierID int64  `json:"courier_id"`
}
