package repo

import (
	"exia/types"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Storer interface {
	GetDb() *gorm.DB
	GetCache() *redis.Client
	Connect()
	Close()
	GetCount(moPtr any) (int, error)

	UserRepo
	RoleRepo
	UserToRoleRepo
	PermRepo
	RoleToPermRepo
}

func WithId(id int) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("id = ?", id)
	}
}

func WithIds(ids []int) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		return d.Where("id in (?)", ids)
	}
}

func WithPageQuery(cond types.PageQuery) types.DbOpt {
	return func(d *gorm.DB) *gorm.DB {
		pageNum := cond.PageNum
		pageSize := cond.PageSize

		if cond.PageNum < 1 {
			pageNum = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}

		if pageSize > 100 {
			pageSize = 100
		}
		offset := (pageNum - 1) * pageSize

		return d.Limit(pageSize).Offset(offset)
	}
}
