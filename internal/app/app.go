package app

import (
	"calendar/config"
	"calendar/internal/controller"
	"calendar/internal/storage"
	"calendar/internal/usecase"
	"calendar/pkg/logger"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func Run(cfg *config.Config) {
	logger := logger.New(cfg.Logger.Level)
	storage := storage.New()

	usecase := usecase.New(storage, logger)
	server := controller.New(cfg.Server.Host, cfg.Server.Port, usecase, logger)

	go func() {
		if err := server.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", slog.Any("error", err))
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	<-signalChan

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Server.Shutdown(ctx); err != nil {
		logger.Error("shutdown server error", slog.Any("error", err))
	}

}
