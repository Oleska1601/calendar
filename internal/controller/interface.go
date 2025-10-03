package controller

import (
	"calendar/internal/entity"
	"time"
)

type UsecaseInterface interface {
	GetEventUsecaseInterface
	ChangeEventUsecaseInterface
}

type GetEventUsecaseInterface interface {
	GetEventsForDay(int64, time.Time) []entity.Event
	GetEventsForWeek(int64, time.Time) []entity.Event
	GetEventsForMonth(int64, time.Time) []entity.Event
}

type ChangeEventUsecaseInterface interface {
	CreateEvent(int64, entity.Event) (int64, error)
	UpdateEvent(int64, entity.Event) error
	DeleteEvent(int64, int64) error
}
