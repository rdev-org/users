package models

import "github.com/uptrace/bun"

type Authentication struct {
	bun.BaseModel `bun:"table:credentials,alias:c"`

	Username string `bun:"username" json:"username"`
	Email    string `bun:"email" json:"email"`
	Password string `bun:"password" json:"password"`
}
