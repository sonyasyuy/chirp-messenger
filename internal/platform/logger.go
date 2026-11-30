package platform

import (
	"log/slog"

	"github.com/sonyasyuy/chirp/internal/config"
)

type SlogLogger struct {
	log *slog.Logger
}

func NewSlogLogger(cfg *config.Config) *SlogLogger {
	var logLevel slog.Level = slog.Level(cfg.LogLevel)
	return &SlogLogger{}
}

func (sl *SlogLogger) convertToLogLevel() {

}

// я создала конфиг и подключила его в менй
// в конфиге хранится урвоень логирвоания
// надо распарсить урвоень логирвоания и создать через него логгер
