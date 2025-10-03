package storage

import (
	"calendar/internal/entity"
	"errors"
)

func (s *Storage) CreateEvent(userID int64, event entity.Event) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event.EventID = s.counter
	s.userEvents[userID] = append(s.userEvents[userID], event.EventID)
	s.events[s.counter] = &event
	s.counter++
	return event.EventID, nil
}

func (s *Storage) UpdateEvent(userID int64, newEvent entity.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	eventIDs, ok := s.userEvents[userID]
	if !ok {
		return errors.New("no events found by provided user id")
	}
	for _, eventID := range eventIDs {
		if _, ok := s.events[eventID]; ok && eventID == newEvent.EventID {
			s.events[eventID].EventName = newEvent.EventName
			s.events[eventID].Date = newEvent.Date
			return nil
		}
	}
	return errors.New("provided event was not found")
}

func (s *Storage) DeleteEvent(userID, deleteEventID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	eventIDs, ok := s.userEvents[userID]
	if !ok {
		return errors.New("no events found by provided user id")
	}
	for _, eventID := range eventIDs {
		if _, ok := s.events[eventID]; ok && eventID == deleteEventID {
			delete(s.events, eventID)
			return nil
		}
	}
	return errors.New("no events found by provided event id")
}
