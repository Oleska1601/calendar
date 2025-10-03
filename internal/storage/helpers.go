package storage

import "time"

func isSameDay(date1, date2 time.Time) bool {
	return date1.Year() == date2.Year() && date1.Month() == date2.Month() && date1.Day() == date2.Day()
}

func isSameWeek(eventDate, startOfWeek, endOfWeek time.Time) bool {
	return (eventDate.Equal(startOfWeek) || eventDate.After(startOfWeek)) && (eventDate.Equal(endOfWeek) || eventDate.Before(endOfWeek))
}

func isSameMonth(date1, date2 time.Time) bool {
	return date1.Year() == date2.Year() && date1.Month() == date2.Month()
}
