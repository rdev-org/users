package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/joho/godotenv"
	"github.com/rdev-org/helpers/app"
	"github.com/rdev-org/helpers/database"
	"github.com/rdev-org/helpers/jwt"
	"github.com/uptrace/bun"
	"google.golang.org/grpc"
)

type Config struct {
	DB               *bun.DB
	SERVICE_NAME     string
	SERVICE_ADDR     string
	GrpcServer       *grpc.Server
	EnableReflection bool
	ShutdownTimeout  time.Duration

	EmailGRPCAddr string
}

func Load(ctx context.Context) (*Config, error) {
	// Ignore error: in containers/prod, variables come from the environment.
	_ = godotenv.Load()

	jwtKey := app.GetEnv("JWT_KEY", "")
	if jwtKey == "" {
		return nil, errors.New("JWT_KEY is required")
	}
	jwt.SetJWTKey(jwtKey)

	enableReflection, err := app.ParseBoolEnv("GRPC_ENABLE_REFLECTION", false)
	if err != nil {
		return nil, err
	}

	shutdownTimeout, err := app.ParsePositiveIntEnv("SHUTDOWN_TIMEOUT", 10)
	if err != nil {
		return nil, err
	}

	db, err := database.NewDBConnect(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	if db == nil {
		return nil, errors.New("database connection is nil")
	}

	grpcServer := app.NewGRPCServer()
	if grpcServer == nil {
		_ = db.Close()
		return nil, errors.New("grpc server is nil")
	}

	return &Config{
		DB:               db,
		SERVICE_NAME:     app.GetEnv("SERVICE_NAME", "User GRPC Service"),
		SERVICE_ADDR:     app.GetEnv("USER_GRPC_ADDR", "localhost:50051"),
		GrpcServer:       grpcServer,
		EnableReflection: enableReflection,
		ShutdownTimeout:  time.Duration(shutdownTimeout) * time.Second,
		EmailGRPCAddr:    app.GetEnv("NOTIFICATION_GRPC_ADDR", "localhost:50052"),
	}, nil
}
