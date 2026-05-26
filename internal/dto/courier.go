package dto

type CreateCourierRequest struct {
	Name          string `json:"name" validate:"required"`
	Phone         string `json:"phone" validate:"required,e164"`
	Status        string `json:"status" validate:"required,oneof=available busy paused"`
	TransportType string `json:"transport_type" validate:"omitempty,oneof=on_foot scooter car"`
}

type UpdateCourierRequest struct {
	ID            int64   `json:"id" validate:"required"`
	Name          *string `json:"name" validate:"omitempty,min=1"`
	Phone         *string `json:"phone" validate:"omitempty,e164"`
	Status        *string `json:"status" validate:"omitempty,oneof=available busy paused"`
	TransportType *string `json:"transport_type" validate:"omitempty,oneof=on_foot scooter car"`
}
