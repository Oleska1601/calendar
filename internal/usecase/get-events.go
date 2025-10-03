package usecase

import (
	"calendar/internal/entity"
	"time"
)

// события на день
func (u *Usecase) GetEventsForDay(userID int64, date time.Time) []entity.Event {
	events := u.storage.GetEventsForDay(userID, date)
	return events
}

// события на неделю
func (u *Usecase) GetEventsForWeek(userID int64, date time.Time) []entity.Event {
	daysToSubstract := (date.Weekday() + 6) % 7
	startOfWeek := date.AddDate(0, 0, -int(daysToSubstract))

	endOfWeek := startOfWeek.AddDate(0, 0, 6)

	startDate := time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, time.UTC)
	endDate := time.Date(endOfWeek.Year(), endOfWeek.Month(), endOfWeek.Day()+1, 0, 0, 0, 0, time.UTC)
	endDate = endDate.Add(-time.Nanosecond)
	events := u.storage.GetEventsForWeek(userID, startDate, endDate)

	return events
}

// события на месяц
func (u *Usecase) GetEventsForMonth(userID int64, date time.Time) []entity.Event {
	events := u.storage.GetEventsForMonth(userID, date)
	return events
}
