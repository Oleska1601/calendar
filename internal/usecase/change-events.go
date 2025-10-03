package usecase

import (
	"calendar/internal/entity"
	"errors"
	"log/slog"
)

func (u *Usecase) CreateEvent(userID int64, event entity.Event) (int64, error) {
	eventID, err := u.storage.CreateEvent(userID, event)
	if err != nil {
		u.logger.Error("create event error", slog.Any("error", err))
		return 0, errors.New("service is unavailable to create event")
	}
	return eventID, nil
}

func (u *Usecase) UpdateEvent(userID int64, event entity.Event) error {
	err := u.storage.UpdateEvent(userID, event)
	if err != nil {
		u.logger.Error("update event error", slog.Any("error", err))
		return errors.New("service is unavailable to update event")
	}
	return nil
}

func (u *Usecase) DeleteEvent(userID, eventID int64) error {
	err := u.storage.DeleteEvent(userID, eventID)
	if err != nil {
		u.logger.Error("delete event error", slog.Any("error", err))
		return errors.New("service is unavailable to delete event")
	}
	return nil
}
