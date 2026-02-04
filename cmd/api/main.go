package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-backend/internal/config"
	"go-backend/internal/handler"
	"go-backend/internal/repository/postgres"
	redisrepo "go-backend/internal/repository/redis"
	"go-backend/internal/service"
	"go-backend/pkg/middleware"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	cfg, err := config.LoadFromEnv()
	if err != nil {
		return err
	}

	db, err := waitForPostgres(ctx, cfg.Postgres.DSN, 30*time.Second)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := postgres.ApplyMigrations(ctx, db.Pool(), "migrations"); err != nil {
		return err
	}

	redisClient := redisrepo.Open(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	defer func() { _ = redisClient.Close() }()
	if err := waitForRedis(ctx, redisClient, 30*time.Second); err != nil {
		return err
	}

	uow := postgres.NewUnitOfWork(db.Pool())

	tm, err := service.NewTokenManager(
		cfg.Auth.Issuer,
		cfg.Auth.AccessTokenSecret,
		cfg.Auth.RefreshTokenSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
	)
	if err != nil {
		return err
	}

	ph := service.NewPasswordHasher(cfg.Auth.BcryptCost)

	authSvc, err := service.NewAuthService(uow, tm, ph, 30*time.Minute, time.Now)
	if err != nil {
		return err
	}
	userSvc := service.NewUserService(uow)

	authMW := middleware.NewAuthMiddleware(tm, time.Now)

	rl := redisrepo.NewRateLimiter(redisClient.Raw())
	rlMW := middleware.RateLimitMiddleware{
		Enabled:  cfg.RateLimit.Enabled,
		Requests: cfg.RateLimit.Requests,
		Window:   cfg.RateLimit.Window,
		Limiter:  rl,
		Now:      time.Now,
	}

	authHandler := &handler.AuthHandler{
		Env:          cfg.Env,
		MaxBodyBytes: cfg.HTTP.MaxRequestBodyBytes,
		Auth:         authSvc,
		Users:        userSvc,
	}

	h := handler.NewRouter(handler.RouterDeps{
		RateLimit: rlMW,
		AuthMW:    authMW,
		Auth:      authHandler,
	})

	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           h,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case <-stop:
		ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctxShutdown)
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func waitForPostgres(ctx context.Context, dsn string, timeout time.Duration) (*postgres.DB, error) {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		db, err := postgres.Open(ctx, dsn)
		if err == nil {
			return db, nil
		}
		lastErr = err
		time.Sleep(1 * time.Second)
	}
	return nil, lastErr
}

func waitForRedis(ctx context.Context, c *redisrepo.Client, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if err := c.Ping(ctx, 2*time.Second); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(1 * time.Second)
	}
	return lastErr
}

