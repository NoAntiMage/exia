package repo

import (
	"context"
	"exia/core/db/mo"
)

type UserToRoleRepo interface {
	AddRolesToUser(ctx context.Context, userId int, roleIds []int) error
	AddUsersToRole(ctx context.Context, roleId int, userIds []int) error
	GetRolesByUsers(ctx context.Context, userIds ...int) (roleIds []int, err error)
	GetUsersByRoles(ctx context.Context, roleIds ...int) (userIds []int, err error)
	DeleteRolesFromUser(ctx context.Context, userId int, roleIds []int) error
	DeleteUsersFromRole(ctx context.Context, roleId int, userIds []int) error

	GetUserToRole(ctx context.Context, userId int, roleId int) (relation mo.UserToRole, err error)
	UpdateUserToRole(ctx context.Context, relation *mo.UserToRole) (err error)
}
