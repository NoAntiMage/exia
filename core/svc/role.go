package svc

import (
	"context"
	"exia/core/db/mo"
)

type RoleSvc interface {
	CreateRole(ctx context.Context, role mo.Role) (newUser mo.Role, err error)
}
