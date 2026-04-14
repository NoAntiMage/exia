package repo

import (
	"context"
	"exia/core/db/mo"
	"exia/types"

	"gorm.io/gorm"
)

type RoleRepo interface {
	CreateRole(ctx context.Context, role mo.Role) (mo.Role, error)
	CreateRoles(ctx context.Context, roles []mo.Role) error
	UpdateRole(ctx context.Context, id int, roleCond mo.Role, rows []string) (err error)
	SaveRole(ctx context.Context, role mo.Role) (err error)
	UpdateRoles(ctx context.Context, roleIds []int, roleCond mo.Role, rows []string) (err error)
	SaveRoles(ctx context.Context, roles []mo.Role) (err error)
	DeleteRole(ctx context.Context, roleId int) error
	DeleteRoles(ctx context.Context, roleIds []int) error

	GetRoleById(ctx context.Context, roleId int) (mo.Role, error)
	GetRole(ctx context.Context, fns ...types.DbOpt) (mo.Role, error)
	GetRoles(ctx context.Context, fns ...types.DbOpt) (Roles []mo.Role, count int, err error)
}

func WithRoleIds(roleIds []int) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("role_id in (?)", roleIds)
	}
}
