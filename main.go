package main

import (
	"log"

	"github.com/rdev-org/helpers/app"
	"github.com/rdev-org/users/config"
	"github.com/rdev-org/users/container"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("User Service error loading config: %v\n", err)
	}

	c := container.NewContainer(&config.Config{
		DB:         cfg.DB,
		GrpcServer: cfg.GrpcServer,
	})
	c.Initialize()

	defer c.Close()

	server := app.Application{
		Name:       cfg.SERVICE_NAME,
		Address:    cfg.SERVICE_ADDR,
		GRPCServer: cfg.GrpcServer,
	}

	server.RunGRPC(func() {
		log.Println("User Service shutting down gracefully...")
		c.Close()
	})
}
