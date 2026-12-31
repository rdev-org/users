package service_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	pb "github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/helpers/jwt"
	"github.com/rdev-org/helpers/parse"
	"github.com/rdev-org/users/models"
	"github.com/rdev-org/users/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockAuthenticationRepo struct {
	getUsernameOrEmail func(ctx context.Context, identifier string) (*models.Authentication, error)
}

func (m *mockAuthenticationRepo) GetUsernameOrEmail(ctx context.Context, identifier string) (*models.Authentication, error) {
	if m.getUsernameOrEmail != nil {
		return m.getUsernameOrEmail(ctx, identifier)
	}

	return &models.Authentication{}, nil
}

var authenticationSvc = service.NewAuthenticationService(&mockAuthenticationRepo{})
var authenticationCtx = context.Background()

func TestAuthenticationServiceLogin(t *testing.T) {

	t.Run("GenerateTokenError", func(t *testing.T) {
		reqContext, _ := parse.ToProtoStruct(map[string]string{
			"IPAddress": "127.0.0.1",
		})

		_, err := authenticationSvc.Login(authenticationCtx, &pb.LoginReq{
			Context:  reqContext,
			Username: "test1",
			Password: "test2",
		})

		if err == nil {
			t.Fatal("Expected error, got nil")
		}
		st, _ := status.FromError(err)
		if st.Code() != codes.Internal {
			t.Errorf("Expected error code %v, got %v", codes.Internal, st.Code())
		}
	})

	t.Run("Success", func(t *testing.T) {
		jwt.SetJWTKey("test_key")

		reqContext, _ := parse.ToProtoStruct(map[string]string{
			"IPAddress": "127.0.0.1",
		})

		_, err := authenticationSvc.Login(authenticationCtx, &pb.LoginReq{
			Context:  reqContext,
			Username: "test1",
			Password: "test2",
		})

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
	})

	t.Run("InvalidCredentials", func(t *testing.T) {
		mockRepo := &mockAuthenticationRepo{
			getUsernameOrEmail: func(ctx context.Context, identifier string) (*models.Authentication, error) {
				return nil, sql.ErrNoRows
			},
		}

		localSvc := service.NewAuthenticationService(mockRepo)

		reqContext, _ := parse.ToProtoStruct(map[string]string{
			"IPAddress": "127.0.0.1",
		})

		_, err := localSvc.Login(authenticationCtx, &pb.LoginReq{
			Context:  reqContext,
			Username: "invalidusername",
			Password: "invalidpassword",
		})

		if err == nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		st, _ := status.FromError(err)
		if st.Code() != codes.Unauthenticated {
			t.Errorf("Expected error code %v, got %v", codes.Unauthenticated, st.Code())
		}
	})

	t.Run("EmptyUsername", func(t *testing.T) {
		reqContext, _ := parse.ToProtoStruct(map[string]string{
			"IPAddress": "127.0.0.1",
		})

		_, err := authenticationSvc.Login(authenticationCtx, &pb.LoginReq{
			Context:  reqContext,
			Username: "",
			Password: "",
		})

		if err == nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		st, _ := status.FromError(err)
		if st.Code() != codes.InvalidArgument {
			t.Errorf("Expected error code %v, got %v", codes.InvalidArgument, st.Code())
		}
	})

	t.Run("SomethingWentWrong", func(t *testing.T) {
		mockRepo := &mockAuthenticationRepo{
			getUsernameOrEmail: func(ctx context.Context, identifier string) (*models.Authentication, error) {
				return nil, fmt.Errorf("Something went wrong")
			},
		}

		localSvc := service.NewAuthenticationService(mockRepo)

		reqContext, _ := parse.ToProtoStruct(map[string]string{
			"IPAddress": "127.0.0.1",
		})

		_, err := localSvc.Login(authenticationCtx, &pb.LoginReq{
			Context:  reqContext,
			Username: "invalidusername",
			Password: "invalidpassword",
		})

		if err == nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		st, _ := status.FromError(err)
		if st.Code() != codes.Internal {
			t.Errorf("Expected error code %v, got %v", codes.Internal, st.Code())
		}
	})
}
