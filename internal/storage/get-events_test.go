package storage_test

import (
	"calendar/internal/entity"
	"calendar/internal/storage"
	"testing"
	"time"
)

func TestStorage_GetEventsForDay(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		userID int64
		date   time.Time
		want   []entity.Event
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := storage.New()
			got := s.GetEventsForDay(tt.userID, tt.date)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetEventsForDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStorage_GetEventsForWeek(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		userID      int64
		startOfWeek time.Time
		endOfWeek   time.Time
		want        []entity.Event
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := storage.New()
			got := s.GetEventsForWeek(tt.userID, tt.startOfWeek, tt.endOfWeek)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetEventsForWeek() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStorage_GetEventsForMonth(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		userID int64
		date   time.Time
		want   []entity.Event
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := storage.New()
			got := s.GetEventsForMonth(tt.userID, tt.date)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("GetEventsForMonth() = %v, want %v", got, tt.want)
			}
		})
	}
}
