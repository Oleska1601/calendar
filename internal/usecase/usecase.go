package usecase

import (
	"calendar/internal"
)

type Usecase struct {
	storage StorageInterface
	logger  internal.LoggerInterface
}

func New(storage StorageInterface, logger internal.LoggerInterface) *Usecase {
	return &Usecase{
		storage: storage,
		logger:  logger,
	}
}
