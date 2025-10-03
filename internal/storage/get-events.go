package storage

import (
	"calendar/internal/entity"
	"time"
)

func (s *Storage) GetEventsForDay(userID int64, date time.Time) []entity.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	eventIDs, ok := s.userEvents[userID]
	if !ok {
		return nil
	}
	events := make([]entity.Event, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		if event, ok := s.events[eventID]; ok && isSameDay(event.Date, date) {
			events = append(events, *event)
		}
	}
	return events
}

func (s *Storage) GetEventsForWeek(userID int64, startOfWeek, endOfWeek time.Time) []entity.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	eventIDs, ok := s.userEvents[userID]
	if !ok {
		return nil
	}
	events := make([]entity.Event, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		if event, ok := s.events[eventID]; ok && isSameWeek(event.Date, startOfWeek, endOfWeek) {
			events = append(events, *event)
		}
	}
	return events
}

func (s *Storage) GetEventsForMonth(userID int64, date time.Time) []entity.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	eventIDs, ok := s.userEvents[userID]
	if !ok {
		return nil
	}
	events := make([]entity.Event, 0, len(eventIDs))
	for _, eventID := range eventIDs {
		if event, ok := s.events[eventID]; ok && isSameMonth(event.Date, date) {
			events = append(events, *event)
		}
	}
	return events
}
