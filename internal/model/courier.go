package model

type Courier struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Phone         string `json:"phone"`
	Status        string `json:"status"`
	TransportType string `json:"transport_type"`
}

type UpdateCourier struct {
	ID            int64
	Name          *string
	Phone         *string
	Status        *string
	TransportType *string
}
