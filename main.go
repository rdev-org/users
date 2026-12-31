package main

import (
	"context"
	"log"
	"time"

	"github.com/rdev-org/helpers/app"
	"github.com/rdev-org/users/config"
	"github.com/rdev-org/users/container"
)

func main() {
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.Load(startupCtx)
	if err != nil {
		log.Fatalf("User Service error loading config: %v", err)
	}

	c := container.NewContainer(cfg)
	if err := c.Initialize(); err != nil {
		log.Fatalf("User Service error initializing container: %v", err)
	}

	server := app.Application{
		Name:            cfg.SERVICE_NAME,
		Address:         cfg.SERVICE_ADDR,
		GRPCServer:      cfg.GrpcServer,
		ShutdownTimeout: 10 * time.Second,
	}

	err = server.RunGRPC(func() {
		log.Println("User Service shutting down gracefully...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := c.Close(shutdownCtx); err != nil {
			log.Printf("User Service shutdown error: %v", err)
		}
	})
	if err != nil {
		log.Fatalf("User Service exited with error: %v", err)
	}
}
