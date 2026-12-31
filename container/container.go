package container

import (
	"context"
	"errors"
	"fmt"
	"time"

	pb "github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/users/config"
	"github.com/rdev-org/users/repository"
	"github.com/rdev-org/users/service"
	"github.com/uptrace/bun"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type Container struct {
	db              *bun.DB
	Name            string
	Address         string
	GrpcServer      *grpc.Server
	ShutdownTimeout time.Duration
	healthSrv       *health.Server
	reflection      bool
}

func NewContainer(cfg *config.Config) *Container {
	return &Container{
		db:              cfg.DB,
		Name:            cfg.SERVICE_NAME,
		Address:         cfg.SERVICE_ADDR,
		GrpcServer:      cfg.GrpcServer,
		reflection:      cfg.EnableReflection, // add this bool to config.Config
		ShutdownTimeout: cfg.ShutdownTimeout,
		healthSrv:       health.NewServer(),
	}
}

func (c *Container) Initialize() error {
	if c.GrpcServer == nil {
		return errors.New("grpc server is nil")
	}

	c.registerAuthenticationService()

	if c.healthSrv != nil {
		healthpb.RegisterHealthServer(c.GrpcServer, c.healthSrv)
		c.healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
		c.healthSrv.SetServingStatus(pb.Authentication_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	}

	if c.reflection {
		reflection.Register(c.GrpcServer)
	}

	return nil
}

func (c *Container) registerAuthenticationService() {
	repo := repository.NewAuthenticationRepository(c.db)
	svc := service.NewAuthenticationService(repo)
	pb.RegisterAuthenticationServer(c.GrpcServer, svc)
}

func (c *Container) Close(ctx context.Context) error {
	if c.healthSrv != nil {
		c.healthSrv.Shutdown()
	}

	if c.GrpcServer != nil {
		stopped := make(chan struct{})
		go func() {
			c.GrpcServer.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-ctx.Done():
			c.GrpcServer.Stop()
		}
	}

	if c.db != nil {
		if err := c.db.Close(); err != nil {
			return fmt.Errorf("close database connection: %w", err)
		}
	}

	return nil
}
