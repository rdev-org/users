package config

import (
	"github.com/joho/godotenv"
	"github.com/rdev-org/helpers/app"
	"github.com/rdev-org/helpers/database"
	"github.com/rdev-org/helpers/jwt"
	"github.com/uptrace/bun"
	"google.golang.org/grpc"
)

type (
	Config struct {
		DB           *bun.DB
		SERVICE_NAME string
		SERVICE_ADDR string
		GrpcServer   *grpc.Server

		EmailGRPCAddr string
	}
)

func Load() (*Config, error) {
	_ = godotenv.Load()

	jwt.SetJWTKey(app.GetEnv("JWT_KEY", ""))

	config := &Config{
		DB:           database.NewDBConnect(),
		SERVICE_NAME: app.GetEnv("SERVICE_NAME", "User GRPC Service"),
		SERVICE_ADDR: app.GetEnv("USER_GRPC_ADDR", "localhost:50051"),
		GrpcServer:   app.NewGRPCServer(),

		EmailGRPCAddr: app.GetEnv("NOTIFICATION_GRPC_ADDR", "localhost:50052"),
	}

	return config, nil
}
