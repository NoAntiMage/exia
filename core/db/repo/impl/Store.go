package impl

import (
	"exia/core/db/mo"
	"exia/core/db/repo"
	"exia/pkg/cache"
	"exia/pkg/db"
	"exia/pkg/logx"
	"log"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Store struct {
	DB    *gorm.DB
	Cache *redis.Client
}

func NewStore() repo.Storer {
	return &Store{
		DB:    db.GetDB().Debug(),
		Cache: cache.GetCache(),
	}
}

func (d *Store) GetDb() *gorm.DB {
	return d.DB
}

func (d *Store) GetCache() *redis.Client {
	return d.Cache
}

func (d *Store) Connect() {
	var err error
	sqlDb, err := d.DB.DB()
	if err != nil {
		panic(err)
	}
	err = sqlDb.Ping()
	if err != nil {
		logx.GetLogger().Warn(err.Error())
		return
	}

	log.Println("Database connected...")

	d.migrate()
}

func (d *Store) migrate() {
	dryRunDB := d.DB.Session(&gorm.Session{DryRun: true}).Debug()

	var err error
	err = dryRunDB.AutoMigrate(mo.Tables...)
	if err != nil {
		log.Println(err)
		return
	}

	log.Println("tables migration done...")
}

func (d *Store) Close() {
	sqlDb, err := d.DB.DB()
	if err != nil {
		logx.GetLogger().Warn(err.Error())
		return
	}
	err = sqlDb.Close()
	if err != nil {
		panic(err)
	}
}

func (d *Store) GetCount(moPtr any) (count int, err error) {
	var num int64
	err = d.DB.Model(moPtr).Where("is_del=?", false).Count(&num).Error
	if err != nil {
		return 0, err
	}
	return int(num), nil
}
