package main

import (
	"log"

	"github.com/rdev-org/helpers/app"
	"github.com/rdev-org/users/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[Main] error loading config: %v\n", err)
	}

	server := app.Application{
		Name:       cfg.SERVICE_NAME,
		Address:    cfg.SERVICE_ADDR,
		GRPCServer: cfg.GrpcServer,
	}

	server.RunGRPC(func() {
		log.Println("User Service shutting down gracefully...")
	})
}
