package pkg

import (
	"exia/pkg/cache"
	"exia/pkg/configx"
	"exia/pkg/db"
	"exia/pkg/logx"
)

func Init() {
	configx.Init()
	logx.Init()
	db.Init()
	cache.Init()
}
