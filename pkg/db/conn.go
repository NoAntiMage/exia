package db

import (
	"exia/pkg/configx"
	"exia/pkg/logx"
	"fmt"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var globalDB *gorm.DB
var once sync.Once

func Init() error {
	var initErr error

	once.Do(func() {
		// 1. 获取配置
		dbConfig := configx.CONFIG.Database

		// 2. 拼接 DSN
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbConfig.User,
			dbConfig.Password,
			dbConfig.Host,
			dbConfig.Port,
			dbConfig.Schema,
		)
		logx.LOG.Info("db dsn: " + dsn)

		// 3. 创建连接
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logx.NewGormLogger(logx.LOG),

			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err != nil {
			initErr = err
			return
		}

		// 4. 赋值给全局单例
		globalDB = db
	})

	return initErr
}

// GetDB 获取全局数据库单例
// 调用前必须先调用 Init() 并确保无错误
func GetDB() *gorm.DB {
	if globalDB == nil {
		logx.LOG.Fatal("database not initialized, please call dbs.Init() first")
	}
	return globalDB
}
