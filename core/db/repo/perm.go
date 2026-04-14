package repo

import (
	"context"
	"exia/core/db/mo"
	"exia/types"
)

type PermRepo interface {
	CreatePerm(ctx context.Context, perm mo.Perm) (mo.Perm, error)
	CreatePerms(ctx context.Context, perms []mo.Perm) error
	UpdatePerm(ctx context.Context, id int, permCond mo.Perm, rows []string) (err error)
	SavePerm(ctx context.Context, perm mo.Perm) (err error)
	UpdatePerms(ctx context.Context, permIds []int, permCond mo.Perm, rows []string) (err error)
	SavePerms(ctx context.Context, perms []mo.Perm) (err error)
	DeletePerm(ctx context.Context, permId int) error
	DeletePerms(ctx context.Context, permIds []int) error

	GetPermById(ctx context.Context, permId int) (mo.Perm, error)
	GetPerm(ctx context.Context, fns ...types.DbOpt) (mo.Perm, error)
	GetPerms(ctx context.Context, fns ...types.DbOpt) (Perms []mo.Perm, count int, err error)
}
