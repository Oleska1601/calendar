package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App    App    `json:"app"`
	Server Server `json:"server"`
	Logger Logger `json:"logger"`
}

type App struct {
	Name    string `json:"name" env:"APP_NAME"`
	Version string `json:"version" env:"APP_VERSION"`
}

type Server struct {
	Host            string        `json:"host" env:"HOST"`
	Port            int           `json:"port" env:"PORT"`
	ShutdownTimeout time.Duration `json:"shutdown_timeout" env:"SHUTDOWN_TIMEOUT"`
}

type Logger struct {
	Level string `json:"level" env:"LOGGER_LEVEL"`
}

func New() (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig("./config/config.yml", &cfg); err != nil {
		return nil, fmt.Errorf("cleanenv.ReadConfig: %w", err)
	}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("cleanenv.ReadEnv: %w", err)
	}
	return &cfg, nil
}
