package container

import (
	"log"

	"github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/users/config"
	"github.com/rdev-org/users/repository"
	"github.com/rdev-org/users/service"
	"github.com/uptrace/bun"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Container struct {
	db         *bun.DB
	GrpcServer *grpc.Server
}

func NewContainer(cfg *config.Config) *Container {
	return &Container{
		db:         cfg.DB,
		GrpcServer: cfg.GrpcServer,
	}
}

func (c *Container) Initialize() {
	c.RegisterAuthenticationService()

	reflection.Register(c.GrpcServer)
}

func (c *Container) RegisterAuthenticationService() {
	r := repository.NewAuthenticationService(c.db)

	s := service.NewAuthenticationService(r)
	users.RegisterAuthenticationServer(c.GrpcServer, s)
}

func (c *Container) Close() {
	if c.db != nil {
		if err := c.db.Close(); err != nil {
			log.Printf("error closing database conn: %v", err)
		}
	}
}
