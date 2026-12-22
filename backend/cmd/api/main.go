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
	// Keep America/Fortaleza available in minimal runtime images.
	_ "time/tzdata"

	"github.com/gildemberg-santos/nextcore/api/internal/config"
	"github.com/gildemberg-santos/nextcore/api/internal/httpapi"
	"github.com/gildemberg-santos/nextcore/api/internal/platform/ratelimit"
	"github.com/gildemberg-santos/nextcore/api/internal/repository"
	"github.com/gildemberg-santos/nextcore/api/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	startup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	store, err := repository.Connect(startup, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close(context.Background()) }()
	if err := store.EnsureIndexes(startup); err != nil {
		return err
	}

	location, err := time.LoadLocation("America/Fortaleza")
	if err != nil {
		return err
	}
	auth := service.NewAuth(store)
	if cfg.HasBootstrap() {
		created, err := auth.BootstrapOwner(startup, cfg.BootstrapName, cfg.BootstrapEmail, cfg.BootstrapPassword)
		if err != nil {
			return err
		}
		if created {
			logger.Info("bootstrap admin created")
		}
	}
	limiter, err := ratelimit.New(5, time.Minute)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: httpapi.NewRouter(httpapi.Dependencies{
			Auth:         auth,
			Business:     service.NewBusiness(store, location),
			Ping:         store.Ping,
			CookieName:   cfg.CookieName,
			CookieSecure: cfg.CookieSecure,
			LoginLimiter: limiter,
			Logger:       logger,

			AllowedOrigin: cfg.AllowedOrigin,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop, release := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer release()
	failed := make(chan error, 1)
	go func() {
		logger.Info("api listening", "port", cfg.Port, "env", cfg.Env)
		failed <- server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-stop.Done():
	}
	shutdown, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	return server.Shutdown(shutdown)
}
