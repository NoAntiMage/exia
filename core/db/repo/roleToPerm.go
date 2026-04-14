package repo

import (
	"context"
	"exia/core/db/mo"
)

type RoleToPermRepo interface {
	AddPermsToRole(ctx context.Context, userId int, roleIds []int) error
	AddRolesToPerm(ctx context.Context, roleId int, userIds []int) error
	GetPermsByRoles(ctx context.Context, roleIds ...int) (permIds []int, err error)
	GetRolesByPerms(ctx context.Context, permIds ...int) (roleIds []int, err error)
	DeletePermsFromRole(ctx context.Context, userId int, roleIds []int) error
	DeleteRolesFromPerm(ctx context.Context, roleId int, userIds []int) error

	GetRoleToPerm(ctx context.Context, userId int, roleId int) (relation mo.RoleToPerm, err error)
	UpdateRoleToPerm(ctx context.Context, relation *mo.RoleToPerm) (err error)
}
