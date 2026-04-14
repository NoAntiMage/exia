package cache

import (
	"context"
	"exia/pkg/configx"
	"exia/pkg/logx"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"
)

var globalCache *redis.Client
var once sync.Once

func Init() error {
	var initErr error

	once.Do(func() {
		cacheConfig := configx.CONFIG.Cache
		rdb := redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%v:%v", cacheConfig.Host, cacheConfig.Port),
			Password: cacheConfig.Password,
			DB:       0,
		})

		_, initErr = rdb.Ping(context.Background()).Result()
		if initErr != nil {
			return
		}

		globalCache = rdb
	})

	return initErr
}

// GetCache 获取全局数据库单例
// 调用前必须先调用 Init() 并确保无错误
func GetCache() *redis.Client {
	if globalCache == nil {
		logx.LOG.Fatal("cache not initialized, please call cache.Init() first")
	}
	return globalCache
}
