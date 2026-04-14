package api

import (
	"exia/core/db/repo"
	"exia/core/svc"
	"exia/global"
	"exia/pkg/tokenx"
	"exia/types"
	"fmt"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	KeyStore    = "STORE"
	KeyService  = "SERVICE"
	KeyTaskPool = "TASK_POOL" // UNDO
	KeyUsername = "USERNAME"
	KeySession  = "SESSION"
)

func StoreMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		store := global.STORE
		c.Set(KeyStore, store)
		c.Next()
	}
}

func Store(c *gin.Context) repo.Storer {
	return c.Value(KeyStore).(repo.Storer)
}

func ServiceMid(service svc.Servicer) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(KeyService, service)
		c.Next()
	}
}

func Service(c *gin.Context) svc.Servicer {
	return c.Value(KeyService).(svc.Servicer)
}

func Session(c *gin.Context) (*types.UserSession, bool) {
	val, ok := c.Value(KeySession).(*types.UserSession)
	return val, ok && val != nil
}

func Username(c *gin.Context) (username string) {
	val := c.Value(KeyUsername).(string)
	return val
}

func HasAuthMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		if global.CONFIG.Mode == "debug" {
			c.Set(KeyUsername, "admin")
			c.Next()
			return
		}
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			Fail(c, fmt.Errorf("no auth"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			Fail(c, fmt.Errorf("Bearer format invalid"))
			c.Abort()
			return
		}
		tokenStr := parts[1]
		session, err := tokenx.ValidateToken(tokenStr)
		if err != nil {
			Fail(c, fmt.Errorf("auth fail: %v", err))
			c.Abort()
			return
		}
		c.Set(KeySession, session)
		c.Set(KeyUsername, session.Username)
		c.Next()
	}
}

func HasPermMid(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if global.CONFIG.Mode == "debug" {
			c.Next()
			return
		}

		session, ok := Session(c)
		if !ok {
			global.LOG.Warnf("session not found")
			Fail(c, fmt.Errorf("no auth"))
			c.Abort()
			return
		}

		username := session.Username
		userPerms := session.Perms
		hasPerm := slices.Contains(userPerms, perm)
		if !hasPerm {
			global.LOG.Warnf("user %v no permission: %v", username, perm)
			Fail(c, fmt.Errorf("no permission"))
			c.Abort()
			return
		}

		c.Next()
	}
}
