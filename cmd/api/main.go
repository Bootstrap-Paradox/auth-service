package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bootstrap-Paradox/auth-service/internal/config"
	"github.com/Bootstrap-Paradox/auth-service/internal/repository"
)

func main(){
	if err := run(); err != nil {
		slog.Error("Application Exited with error", "error",err);
		os.Exit(1)
	}
}

func run() error {
	conf, err := config.Load()
	if err != nil{
		return err
	}

	// Initialize Logger
	logger := setupLogger(conf.AppEnv)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbPool, err := initDB(ctx, conf)
	if err!= nil{
		return fmt.Errorf("Database Initialization Failed: %w", err)
	}
	defer func() {
		logger.Info("closing database connection pool")
		dbPool.Close()
	}()

	// Wire up SQLC Repositories
	queries :=  repository.New(dbPool)
	_ = queries

	logger.Info(
		"auth_service_initialization",
		"env", conf.AppEnv,
		"http_port", conf.HTTPPort,
		"grpc_port", conf.GRPCPort,
	)

	<-ctx.Done()
	logger.Info("shutdown signal received, draining connections...")

	return nil
}

// Database Pool initialization
func initDB(ctx context.Context, conf *config.Config) (*pgxpool.Pool, error){

	poolConf, err := pgxpool.ParseConfig(conf.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	poolConf.MaxConns = conf.DBMaxConns
	poolConf.MinConns = conf.DBMinConns
	poolConf.MaxConnLifetime = conf.DBMaxConnLifetime
	poolConf.MaxConnIdleTime = conf.DBMaxConnIdleTime

	connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(connectCtx, poolConf)
	if err != nil {
		return nil, fmt.Errorf("create PGX Pool: %w", err)
	}

	if err := pool.Ping(connectCtx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// Logger initialization
func setupLogger(env string) *slog.Logger {
	if env == "production" {
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}