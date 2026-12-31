package service

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"
	"uuid"

	pb "github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/helpers/jwt"
	"github.com/rdev-org/users/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthenticationService interface {
	pb.AuthenticationServer
}

type authenticationSvc struct {
	pb.UnimplementedAuthenticationServer

	r repository.AuthenticationRepository
}

func NewAuthenticationService(r repository.AuthenticationRepository) AuthenticationService {
	return &authenticationSvc{
		r: r,
	}
}

func (s *authenticationSvc) Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginRes, error) {
	username := strings.TrimSpace(req.GetUsername())
	if username == "" {
		return nil, status.Error(codes.InvalidArgument, "username is required")
	}

	user, err := s.r.GetUsernameOrEmail(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		log.Printf("[Authentication] service - get username or email: %v", err)
		return nil, status.Error(codes.Internal, "something went wrong")
	}

	_ = user // TODO: verify password hash and sign JWT/session token.

	token, err := jwt.GenerateToken(uuid.NewV4())

	if err != nil {
		log.Printf("[Authentication] service - generate token: %v", err)
		return nil, status.Error(codes.Internal, "something went wrong")
	}

	return &pb.LoginRes{Token: token}, nil
}
