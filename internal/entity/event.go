package entity

import "time"

type Event struct {
	EventID   int64     `json:"event_id" example:"1" validate:"required"`
	Date      time.Time `json:"date" example:"2025-10-03" validate:"required"`
	EventName string    `json:"event_name" example:"meeting with Bob" validate:"required"`
}

type CreateEventRequest struct {
	Date      string `json:"date" example:"2025-10-03" validate:"required"`
	EventName string `json:"event_name" example:"meeting with Bob" validate:"required"`
}

type UpdateEventRequest struct {
	EventID   int64  `json:"event_id" example:"1" validate:"required"`
	Date      string `json:"date" example:"2025-10-03" validate:"required"`
	EventName string `json:"event_name" example:"meeting with Bob" validate:"required"`
}
