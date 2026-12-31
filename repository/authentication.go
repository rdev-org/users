package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/rdev-org/users/models"
	"github.com/uptrace/bun"
)

type AuthenticationRepository interface {
	GetUsernameOrEmail(ctx context.Context, identifier string) (*models.Authentication, error)
}

type authenticationRepo struct {
	db *bun.DB
}

func NewAuthenticationRepository(db *bun.DB) AuthenticationRepository {
	return &authenticationRepo{db: db}
}

func (r *authenticationRepo) GetUsernameOrEmail(ctx context.Context, identifier string) (*models.Authentication, error) {
	normalized := strings.TrimSpace(identifier)
	auth := new(models.Authentication)

	err := r.db.NewSelect().
		Model(auth).
		WhereGroup("AND", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.
				Where("username = ?", normalized).
				WhereOr("LOWER(email) = LOWER(?)", normalized)
		}).
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("get authentication by username or email: %w", err)
	}

	return auth, nil
}
