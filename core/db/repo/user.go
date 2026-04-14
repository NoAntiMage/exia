package repo

import (
	"context"
	"exia/core/db/mo"
	"exia/types"

	"gorm.io/gorm"
)

type UserRepo interface {
	CreateUser(ctx context.Context, user mo.User) (mo.User, error)
	CreateUsers(ctx context.Context, users []mo.User) error
	UpdateUser(ctx context.Context, id int, userCond mo.User, rows []string) (err error)
	SaveUser(ctx context.Context, user mo.User) (err error)
	UpdateUsers(ctx context.Context, userIds []int, userCond mo.User, rows []string) (err error)
	SaveUsers(ctx context.Context, users []mo.User) (err error)
	DeleteUser(ctx context.Context, userId int) error
	DeleteUsers(ctx context.Context, userIds []int) error

	GetUserById(ctx context.Context, userId int) (mo.User, error)
	GetUser(ctx context.Context, fns ...types.DbOpt) (mo.User, error)
	GetUsers(ctx context.Context, fns ...types.DbOpt) (Users []mo.User, count int, err error)
}

func WithUsername(username string) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("username = ?", username)
	}
}

func WithUsernameLike(username string) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("username LIKE ?", username+"%")
	}
}

func WithRealnameLike(realname string) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("realname LIKE ?", realname+"%")
	}
}

func WithPassword(password string) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("password = ?", password)
	}
}

func WithUserIds(userIds []int) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("user_id in (?)", userIds)
	}
}
