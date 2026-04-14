package api

import (
	"exia/core/api/errs"
	"exia/core/api/types"
	"exia/core/db/mo"
	"exia/core/db/repo"
	"exia/core/svc"
	"exia/global"
	"exia/pkg/arrayx"
	"exia/pkg/stringx"
	typ "exia/types"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

const (
	KeyUser        = "USER"
	KeyUserService = "USER_SERVICE"
)

// @Summary Creates a user
// @Description Creates a new user
// @Tags user
// @Accept  json
// @Produce  json
// @Param user body types.CreateUserReq true "user data"
// @Success 200 {object} mo.User "user created"
// @Failure 200 "user creation failed"
// @Router /system/users/create [post]
func CreateUser(c *gin.Context) {
	var user mo.User
	if err := c.Bind(&user); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	if len(user.Username) < 3 {
		Fail(c, errors.New("username length should be more than 3"))
		return
	}
	if len(user.Password) < 6 {
		Fail(c, errors.New("password length should be more than 6"))
		return
	}

	service, ok := Service(c).(svc.UserSvc)
	if !ok {
		global.LOG.Warn(errs.ErrServiceNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}

	_, err := service.GetUserByUsername(c.Request.Context(), user.Username)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if err == nil { //! found same username
		err := errors.New("username occupied")
		Fail(c, err)
		return
	}

	//! if errors.Is(err, errs.ErrNotFound)
	newUser, err := service.CreateUser(c.Request.Context(), user)
	if err != nil {
		global.LOG.Warnf("create user %v fail: %w", user.Username, err)
		Fail(c, errs.ErrBadGateway)
		return
	}

	global.LOG.Infof("create user %v successfully", user)
	Succ(c, newUser)
}

// @Summary Fetches all users
// @Description Fetches a list of all users
// @Tags user
// @Produce  json
// @Param page query string false "pagination page num"
// @Param perPage query string false "pagination per page num"
// @Param username query string false "username"
// @Param realname query string false "realname"
// @Success 200 {object} types.ArrayResp[mo.User] "Users"
// @Router /system/users/json [get]
func GetUsers(c *gin.Context) {
	username := c.Query("username")
	realname := c.Query("realname")
	var opts []typ.DbOpt
	if username != "" {
		opts = append(opts, repo.WithUsernameLike(username))
	}
	if realname != "" {
		opts = append(opts, repo.WithRealnameLike(realname))
	}
	pageCond := ParsePageQuery(c)
	opts = append(opts, repo.WithPageQuery(pageCond))
	userRepo := Store(c).(repo.UserRepo)
	users, count, err := userRepo.GetUsers(c.Request.Context(), opts...)
	if err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if len(users) == 0 {
		global.LOG.Warn(errs.ErrNotFound)
		Fail(c, errs.ErrNotFound)
		return
	}
	result := types.ArrayResp[mo.User]{
		Items: users,
		Total: count,
		Page:  pageCond.PageNum,
	}
	global.LOG.Info("get users %v", users)
	Succ(c, result)
	return
}

// @Summary Deletes users
// @Description Deletes users by user Ids
// @Tags user
// @Param ids query string true "User Ids"
// @Success 200 "Users deleted"
// @Router /system/users/ [delete]
func DeleteUsers(c *gin.Context) {
	idsQuery, ok := c.GetQuery("ids")
	if !ok {
		global.LOG.Warnf("invalid ids: %w", errs.ErrBadRequest)
		Fail(c, errs.ErrBadRequest)
		return
	}
	ids, err := ParseQueryIds(idsQuery)
	if err != nil {
		global.LOG.Warnf("invalid ids %v :%w", ids, err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	targetIds := arrayx.ArrayFilter(ids, func(s int) bool {
		// UNDO whitelist fliter.
		return false
	})
	userRepo, ok := Store(c).(repo.UserRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	err = userRepo.DeleteUsers(c.Request.Context(), targetIds)
	if err != nil {
		global.LOG.Warnf("delete users %v fail: %v", targetIds, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Info("delete users %v successfully", targetIds)
	Succ(c, nil)
	return
}

func GetUserMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			global.LOG.Warn(err)
			Fail(c, fmt.Errorf("user id parse fail"))
			c.Abort()
			return
		}

		store, ok1 := c.Get(KeyStore)
		userRepo, ok2 := store.(repo.UserRepo)
		if !ok1 || !ok2 {
			Fail(c, errs.ErrStoreNotFound)
			c.Abort()
			return
		}
		targetUser, err := userRepo.GetUserById(c.Request.Context(), userId)
		if err != nil && errors.Is(errs.ErrNotFound, err) {
			global.LOG.Warnf("get user %v fail: %v", userId, err)
			Fail(c, errs.ErrNotFound)
			c.Abort()
			return
		}
		if err != nil {
			global.LOG.Warn(err)
			Fail(c, errs.ErrBadGateway)
			c.Abort()
			return
		}
		global.LOG.Infof("get user %v successfully", targetUser.Id)
		c.Set(KeyUser, targetUser)
		c.Next()
	}
}

// @Summary Fetches a user profile
// @Description Fetches a user profile by user Id
// @Tags user
// @Param id path int true "User Id"
// @Produce  json
// @Success 200 {object} mo.User "User profile"
// @Router /system/users/{id}/json [get]
func GetUser(c *gin.Context) {
	if user, ok := c.Get(KeyUser); ok {
		Succ(c, user)
		return
	} else {
		Fail(c, errs.ErrNotFound)
		return
	}
}

// @Summary Updates user details
// @Description Updates user details by user Id
// @Tags user
// @Accept  json
// @Produce  json
// @Param id path int true "User Id"
// @Param user body types.UpdateUserReq true "User data"
// @Success 200 "User Updated"
// @Router /system/users/{id}/update [post]
func UpdateUser(c *gin.Context) {
	targetUser := c.Value(KeyUser).(mo.User)
	var userCond mo.User
	if err := c.Bind(&userCond); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	userRepo, ok := Store(c).(repo.UserRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	rows := stringx.FieldsToSqlName(types.UpdateUserReq{})
	if err := userRepo.UpdateUser(c.Request.Context(), targetUser.Id, userCond, rows); err != nil {
		global.LOG.Warnf("update user %v fail: %v", targetUser.Id, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Infof("update user %v successfully", targetUser.Id)
	Succ(c, nil)
}

// @Summary Deletes user
// @Description Deletes a user by user Id
// @Tags user
// @Param id path int true "User Id"
// @Success 200 "User deleted"
// @Router /system/users/{id}/ [delete]
func DeleteUser(c *gin.Context) {
	targetUser := c.Value(KeyUser).(mo.User)
	userRepo, ok := Store(c).(repo.UserRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if err := userRepo.DeleteUser(c.Request.Context(), targetUser.Id); err != nil {
		global.LOG.Warnf("delete user %v fail: %w", targetUser.Id, err)
		Fail(c, err)
		return
	}
	global.LOG.Infof("delete user %v successfully", targetUser.Id)
	Succ(c, nil)
}

func GetUserServiceMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		userSvc := Service(c)
		c.Set(KeyUserService, userSvc)
		c.Next()
	}
}
