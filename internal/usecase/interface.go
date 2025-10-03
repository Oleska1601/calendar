package usecase

import (
	"calendar/internal/entity"
	"time"
)

type StorageInterface interface {
	GetEventStorageInterface
	ChangeEventStorageInterface
}

type GetEventStorageInterface interface {
	GetEventsForDay(int64, time.Time) []entity.Event
	GetEventsForMonth(int64, time.Time) []entity.Event
	GetEventsForWeek(int64, time.Time, time.Time) []entity.Event
}

type ChangeEventStorageInterface interface {
	CreateEvent(int64, entity.Event) (int64, error)
	UpdateEvent(int64, entity.Event) error
	DeleteEvent(int64, int64) error
}
