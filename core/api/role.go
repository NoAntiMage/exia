package api

import (
	"exia/core/api/errs"
	"exia/core/api/types"
	"exia/core/db/mo"
	"exia/core/db/repo"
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
	KeyRole        = "ROLE"
	KeyRoleService = "ROLE_SERVICE"
)

// @Summary Creates a role
// @Description Creates a new role
// @Tags role
// @Accept  json
// @Produce  json
// @Param role body types.CreateRoleReq true "role data"
// @Success 200 {object} mo.Role "role created"
// @Failure 200 "role creation failed"
// @Router /system/roles/create [post]
func CreateRole(c *gin.Context) {
	var role mo.Role
	if err := c.Bind(&role); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	roleRepo, ok := Store(c).(repo.RoleRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	newRole, err := roleRepo.CreateRole(c.Request.Context(), role)
	if err != nil {
		global.LOG.Warnf("create role %v fail: %w", role, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Infof("create role %v successfully", role)
	Succ(c, newRole)
}

// @Summary Fetches all roles
// @Description Fetches a list of all roles
// @Tags role
// @Produce  json
// @Param page query string false "pagination page num"
// @Param perPage query string false "pagination per page num"
// @Success 200 {object} types.ArrayResp[mo.Role] "Roles"
// @Router /system/roles/json [get]
func GetRoles(c *gin.Context) {
	var opts []typ.DbOpt

	pageCond := ParsePageQuery(c)
	opts = append(opts, repo.WithPageQuery(pageCond))
	roleRepo := Store(c).(repo.RoleRepo)
	roles, count, err := roleRepo.GetRoles(c.Request.Context(), opts...)
	if err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if len(roles) == 0 {
		global.LOG.Warn(errs.ErrNotFound)
		Fail(c, errs.ErrNotFound)
		return
	}
	result := types.ArrayResp[mo.Role]{
		Items: roles,
		Total: count,
		Page:  pageCond.PageNum,
	}
	global.LOG.Info("get roles %v", roles)
	Succ(c, result)
	return
}

// @Summary Deletes roles
// @Description Deletes roles by role Ids
// @Tags role
// @Param ids query string true "Role Ids"
// @Success 200 "Roles deleted"
// @Router /system/roles/ [delete]
func DeleteRoles(c *gin.Context) {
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
	roleRepo, ok := Store(c).(repo.RoleRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	err = roleRepo.DeleteRoles(c.Request.Context(), targetIds)
	if err != nil {
		global.LOG.Warnf("delete roles %v fail: %v", targetIds, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Info("delete roles %v successfully", targetIds)
	Succ(c, nil)
	return
}

func GetRoleMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleId, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			global.LOG.Warn(err)
			Fail(c, fmt.Errorf("role id parse fail"))
			c.Abort()
			return
		}

		store, ok1 := c.Get(KeyStore)
		roleRepo, ok2 := store.(repo.RoleRepo)
		if !ok1 || !ok2 {
			Fail(c, errs.ErrStoreNotFound)
			c.Abort()
			return
		}
		targetRole, err := roleRepo.GetRoleById(c.Request.Context(), roleId)
		if err != nil && errors.Is(errs.ErrNotFound, err) {
			global.LOG.Warnf("get role %v fail: %v", roleId, err)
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
		global.LOG.Infof("get role %v successfully", targetRole.Id)
		c.Set(KeyRole, targetRole)
		c.Next()
	}
}

// @Summary Fetches a role profile
// @Description Fetches a role profile by role Id
// @Tags role
// @Param id path int true "Role Id"
// @Produce  json
// @Success 200 {object} mo.Role "Role profile"
// @Router /system/roles/{id}/json [get]
func GetRole(c *gin.Context) {
	if role, ok := c.Get(KeyRole); ok {
		Succ(c, role)
		return
	} else {
		Fail(c, errs.ErrNotFound)
		return
	}
}

// @Summary Updates role details
// @Description Updates role details by role Id
// @Tags role
// @Accept  json
// @Produce  json
// @Param id path int true "Role Id"
// @Param role body types.UpdateRoleReq true "Role data"
// @Success 200 "Role Updated"
// @Router /system/roles/{id}/update [post]
func UpdateRole(c *gin.Context) {
	targetRole := c.Value(KeyRole).(mo.Role)
	var roleCond mo.Role
	if err := c.Bind(&roleCond); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	roleRepo, ok := Store(c).(repo.RoleRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	rows := stringx.FieldsToSqlName(types.UpdateRoleReq{})
	if err := roleRepo.UpdateRole(c.Request.Context(), targetRole.Id, roleCond, rows); err != nil {
		global.LOG.Warnf("update role %v fail: %v", targetRole.Id, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Infof("update role %v successfully", targetRole.Id)
	Succ(c, nil)
}

// @Summary Deletes role
// @Description Deletes a role by role Id
// @Tags role
// @Param id path int true "Role Id"
// @Success 200 "Role deleted"
// @Router /system/roles/{id}/ [delete]
func DeleteRole(c *gin.Context) {
	targetRole := c.Value(KeyRole).(mo.Role)
	roleRepo, ok := Store(c).(repo.RoleRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if err := roleRepo.DeleteRole(c.Request.Context(), targetRole.Id); err != nil {
		global.LOG.Warnf("delete role %v fail: %w", targetRole.Id, err)
		Fail(c, err)
		return
	}
	global.LOG.Infof("delete role %v successfully", targetRole.Id)
	Succ(c, nil)
}

func GetRoleServiceMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleSvc := Service(c)
		c.Set(KeyRoleService, roleSvc)
		c.Next()
	}
}
