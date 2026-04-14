package svc

import (
	"context"
	"exia/core/db/mo"
)

type UserSvc interface {
	CreateUser(ctx context.Context, user mo.User) (newUser mo.User, err error)
	GetUserByUsername(ctx context.Context, username string) (targetUser mo.User, err error)
	DeleteUser(ctx context.Context, user mo.User) (err error)
}
