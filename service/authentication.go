package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/users/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthenticationService interface {
	users.AuthenticationServer
}

type authenticationSvc struct {
	users.UnimplementedAuthenticationServer

	r repository.AuthenticationRepository
}

func NewAuthenticationService(r repository.AuthenticationRepository) AuthenticationService {
	return &authenticationSvc{
		r: r,
	}
}

func (s *authenticationSvc) Login(ctx context.Context, req *users.LoginReq) (*users.LoginRes, error) {
	user, err := s.r.GetUsernameOrEmail(ctx, req.GetUsername())
	if err != nil {
		log.Printf("[Authentication] service - get username or email %v", err)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "user not found")
		}

		return nil, status.Error(codes.Internal, "something went wrong.")
	}

	fmt.Println()
	fmt.Println("USER: ", user)
	fmt.Println()

	return &users.LoginRes{Token: "12345"}, nil
}
