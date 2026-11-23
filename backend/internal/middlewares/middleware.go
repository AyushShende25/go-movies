package middlewares

import (
	"log/slog"

	"github.com/AyushShende25/go-movies/internal/config"
	"github.com/AyushShende25/go-movies/internal/httpx"
)

type Middleware struct {
	logger *slog.Logger
	eh     *httpx.ErrorHandler
	cfg    *config.Config
}

func New(logger *slog.Logger, eh *httpx.ErrorHandler) *Middleware {
	return &Middleware{
		logger: logger,
		eh:     eh,
	}
}
