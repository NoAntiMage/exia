package api

import (
	"exia/core/api/errs"
	"exia/core/api/types"
	"exia/core/svc"
	"exia/global"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

// @Summary Login
// @Description Login by username & password
// @Tags auth
// @Accept  json
// @Produce  json
// @Param user body types.LoginReq true "auth data"
// @Success 200 {string} types.LoginResp "access token"
// @Failure 200 "login failed"
// @Router /auth/login [post]
func Login(c *gin.Context) {
	var req types.LoginReq
	if err := c.ShouldBind(&req); err != nil {
		global.LOG.Warnf("param invalid %v", err)
		Fail(c, errs.ErrBadRequest)
		return
	}

	service, ok := Service(c).(svc.AuthSvc)
	if !ok {
		global.LOG.Warnf(errs.ErrServiceNotFound.Error())
		Fail(c, errs.ErrBadGateway)
		return
	}
	token, err := service.Login(c, req)
	if err != nil {
		global.LOG.Warnf("user %s login failed : %w", req.Username, err)
		Fail(c, errors.New("login failed"))
		return
	}
	global.LOG.Infof("user %s login successfully", req.Username)
	Succ(c, types.LoginResp{
		Username:    req.Username,
		AccessToken: token,
	})
}

// @Summary Logout
// @Description Logout
// @Tags auth
// @Accept  json
// @Produce  json
// @Success 200 {object} types.LogoutResp "logout successfully"
// @Failure 200 "logout failed"
// @Router /auth/logout [get]
func Logout(c *gin.Context) {
	username := Username(c)
	service := Service(c).(svc.AuthSvc)
	err := service.Logout(c, username)
	if err != nil {
		global.LOG.Warnf("user %s logout fail:%w", username, err)
		Fail(c, errors.New("logout failed"))
		return
	}
	global.LOG.Infof("user %s logout successfully", username)
	Succ(c, types.LogoutResp{
		HasLogout: true,
	})
}
