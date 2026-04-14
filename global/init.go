package global

import (
	"exia/core/db/repo"
	"exia/core/db/repo/impl"
	"exia/pkg/configx"
	"exia/pkg/logx"
	"fmt"

	"go.uber.org/zap"
)

var CONFIG configx.GlobalConfig
var LOG *zap.SugaredLogger
var STORE repo.Storer

func Init() {
	LOG = logx.GetLogger()
	CONFIG = configx.GetConfig()
	STORE = impl.NewStore()
	fmt.Printf("%+v\n", STORE)
}
