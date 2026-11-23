package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AyushShende25/go-movies/internal/config"
	"github.com/AyushShende25/go-movies/internal/database"
	"github.com/AyushShende25/go-movies/internal/handlers"
	"github.com/AyushShende25/go-movies/internal/httpx"
	"github.com/AyushShende25/go-movies/internal/middlewares"
	"github.com/AyushShende25/go-movies/internal/repositories"
	"github.com/AyushShende25/go-movies/internal/router"
	"github.com/AyushShende25/go-movies/internal/utils"
)

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	errHandler := httpx.NewErrorHandler(logger)
	mw := middlewares.New(logger, errHandler)

	movieRepo := repositories.NewMovieRepository(db)
	movieHandler := handlers.NewMovieHandler(movieRepo, *errHandler)

	mux := router.New(router.Dependencies{
		MovieHandler: movieHandler,
	})

	handler := utils.ApplyMiddlewares(mux, mw.EnableCors, mw.RequestID, mw.RecoverPanic)
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	shutdownError := make(chan error, 1)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

		s := <-quit
		signal.Stop(quit)

		logger.Info("caught signal, shutting down server", slog.String("signal", s.String()))

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		shutdownError <- server.Shutdown(ctx)
	}()

	logger.Info("starting server", slog.String("addr", server.Addr))

	err = server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	if err := <-shutdownError; err != nil {
		return err
	}

	logger.Info("stopped server", slog.String("addr", server.Addr))
	return nil
}
