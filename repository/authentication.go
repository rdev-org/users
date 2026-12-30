package repository

import (
	"context"

	"github.com/rdev-org/users/models"
	"github.com/uptrace/bun"
)

type AuthenticationRepository interface {
	GetUsernameOrEmail(ctx context.Context, identifer string) (*models.Authentication, error)
}

type authenticationRepo struct {
	db *bun.DB
}

func NewAuthenticationService(db *bun.DB) AuthenticationRepository {
	return &authenticationRepo{db: db}
}

func (r *authenticationRepo) GetUsernameOrEmail(ctx context.Context, identifier string) (*models.Authentication, error) {
	var auth = new(models.Authentication)

	err := r.db.NewSelect().Model(auth).WhereGroup("OR", func(sq *bun.SelectQuery) *bun.SelectQuery {
		return sq.WhereOr("username = ?", identifier).WhereOr("email = ?", identifier)
	}).Scan(ctx)

	if err != nil {
		return nil, err
	}

	return auth, nil
}
