package api

import (
	"exia/core/svc"
	"exia/global"
	"time"

	_ "exia/docs"

	"github.com/gin-gonic/gin"

	ginzap "github.com/gin-contrib/zap"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(service svc.Servicer) *gin.Engine {
	r := gin.New()

	r.Use(ginzap.Ginzap(global.LOG.Desugar(), time.RFC3339, true))
	r.Use(ginzap.RecoveryWithZap(global.LOG.Desugar(), true))
	r.Use(ginzap.RecoveryWithZap(global.LOG.Desugar(), true))

	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	initApi := r.Group("/api")
	initApi.Use()
	publicApi := initApi.Group("")
	{
		publicApi.POST("/debug", Debug)
		publicApi.GET("/ping", Ping)
		publicApi.GET("/undo", Undo)
		publicApi.GET("/info", GetSystemInfo)
	}

	bizApi := initApi.Group("")
	bizApi.Use(StoreMid(), ServiceMid(service))
	{
		bizApi.POST("/auth/login", Login)
	}

	authApi := bizApi.Group("")
	authApi.Use(HasAuthMid())
	{
		//=== authentication api
		authApi.GET("/auth/logout", Logout)
	}

	systemApi := authApi.Group("/system")
	{
		//=== user api ===
		usersApi := systemApi.Group("/users")
		usersApi.Use(GetUserServiceMid())
		usersApi.POST("/create", HasPermMid("system:users:create"), CreateUser)
		usersApi.GET("/json", HasPermMid("system:users:json"), GetUsers)
		usersApi.DELETE("/", HasPermMid("system:users:delete"), DeleteUsers)

		userApi := usersApi.Group("/:id")
		userApi.Use(GetUserMid())
		userApi.GET("/json", HasPermMid("system:user:json"), GetUser)
		userApi.POST("/update", HasPermMid("system:user:update"), UpdateUser)
		userApi.DELETE("/", HasPermMid("system:user:delete"), DeleteUser)
	}
	{
		//=== role api ===
		rolesApi := systemApi.Group("/roles")
		rolesApi.Use(GetUserServiceMid())
		rolesApi.POST("/create", HasPermMid("system:roles:create"), CreateRole)
		rolesApi.GET("/json", HasPermMid("system:roles:json"), GetRoles)
		rolesApi.DELETE("/", HasPermMid("system:roles:delete"), DeleteRoles)

		roleApi := rolesApi.Group("/:id")
		roleApi.Use(GetRoleMid())
		roleApi.GET("/json", HasPermMid("system:role:json"), GetRole)
		roleApi.POST("/update", HasPermMid("system:role:update"), UpdateRole)
		roleApi.DELETE("/", HasPermMid("system:role:delete"), DeleteRole)
	}
	{
		//=== permission api ===
		permsApi := systemApi.Group("/permissions")
		permsApi.Use(GetPermServiceMid())
		permsApi.POST("/create", HasPermMid("system:permissions:create"), CreatePerm)
		permsApi.GET("/json", HasPermMid("system:permissions:json"), GetPerms)
		permsApi.DELETE("/", HasPermMid("system:permissions:delete"), DeletePerms)

		permApi := permsApi.Group("/:id")
		permApi.Use(GetPermMid())
		permApi.GET("/json", HasPermMid("system:permission:json"), GetPerm)
		permApi.POST("/update", HasPermMid("system:permission:update"), UpdatePerm)
		permApi.DELETE("/", HasPermMid("system:permission:delete"), DeletePerm)
	}
	return r

}
