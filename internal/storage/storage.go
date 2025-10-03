package storage

import (
	"calendar/internal/entity"
	"sync"
)

type Storage struct {
	mu         sync.RWMutex
	events     map[int64]*entity.Event // map[eventID]Event
	userEvents map[int64][]int64       // map[userID][]eventIDs
	counter    int64                   // for eventIDs
}

func New() *Storage {
	return &Storage{
		events:     make(map[int64]*entity.Event),
		userEvents: make(map[int64][]int64),
		counter:    1,
	}
}
