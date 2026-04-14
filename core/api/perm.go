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
	KeyPerm        = "PERM"
	KeyPermService = "PERM_SERVICE"
)

// @Summary Creates a perm
// @Description Creates a new perm
// @Tags perm
// @Accept  json
// @Produce  json
// @Param perm body types.CreatePermReq true "perm data"
// @Success 200 {object} mo.Perm "perm created"
// @Failure 200 "perm creation failed"
// @Router /system/perms/create [post]
func CreatePerm(c *gin.Context) {
	var perm mo.Perm
	if err := c.Bind(&perm); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	permRepo, ok := Store(c).(repo.PermRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	newPerm, err := permRepo.CreatePerm(c.Request.Context(), perm)
	if err != nil {
		global.LOG.Warnf("create perm %v fail: %w", perm, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Infof("create perm %v successfully", perm)
	Succ(c, newPerm)
}

// @Summary Fetches all perms
// @Description Fetches a list of all perms
// @Tags perm
// @Produce  json
// @Param page query string false "pagination page num"
// @Param perPage query string false "pagination per page num"
// @Success 200 {object} types.ArrayResp[mo.Perm] "Perms"
// @Router /system/perms/json [get]
func GetPerms(c *gin.Context) {
	var opts []typ.DbOpt
	pageCond := ParsePageQuery(c)
	opts = append(opts, repo.WithPageQuery(pageCond))
	permRepo := Store(c).(repo.PermRepo)
	perms, count, err := permRepo.GetPerms(c.Request.Context(), opts...)
	if err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if len(perms) == 0 {
		global.LOG.Warn(errs.ErrNotFound)
		Fail(c, errs.ErrNotFound)
		return
	}
	result := types.ArrayResp[mo.Perm]{
		Items: perms,
		Total: count,
		Page:  pageCond.PageNum,
	}
	global.LOG.Info("get perms %v", perms)
	Succ(c, result)
	return
}

// @Summary Deletes perms
// @Description Deletes perms by perm Ids
// @Tags perm
// @Param ids query string true "Perm Ids"
// @Success 200 "Perms deleted"
// @Router /system/perms/ [delete]
func DeletePerms(c *gin.Context) {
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
	permRepo, ok := Store(c).(repo.PermRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	err = permRepo.DeletePerms(c.Request.Context(), targetIds)
	if err != nil {
		global.LOG.Warnf("delete perms %v fail: %v", targetIds, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Info("delete perms %v successfully", targetIds)
	Succ(c, nil)
	return
}

func GetPermMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		permId, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			global.LOG.Warn(err)
			Fail(c, fmt.Errorf("perm id parse fail"))
			c.Abort()
			return
		}

		store, ok1 := c.Get(KeyStore)
		permRepo, ok2 := store.(repo.PermRepo)
		if !ok1 || !ok2 {
			Fail(c, errs.ErrStoreNotFound)
			c.Abort()
			return
		}
		targetPerm, err := permRepo.GetPermById(c.Request.Context(), permId)
		if err != nil && errors.Is(errs.ErrNotFound, err) {
			global.LOG.Warnf("get perm %v fail: %v", permId, err)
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
		global.LOG.Infof("get perm %v successfully", targetPerm.Id)
		c.Set(KeyPerm, targetPerm)
		c.Next()
	}
}

// @Summary Fetches a perm profile
// @Description Fetches a perm profile by perm Id
// @Tags perm
// @Param id path int true "Perm Id"
// @Produce  json
// @Success 200 {object} mo.Perm "Perm profile"
// @Router /system/perms/{id}/json [get]
func GetPerm(c *gin.Context) {
	if perm, ok := c.Get(KeyPerm); ok {
		Succ(c, perm)
		return
	} else {
		Fail(c, errs.ErrNotFound)
		return
	}
}

// @Summary Updates perm details
// @Description Updates perm details by perm Id
// @Tags perm
// @Accept  json
// @Produce  json
// @Param id path int true "Perm Id"
// @Param perm body types.UpdatePermReq true "Perm data"
// @Success 200 "Perm Updated"
// @Router /system/perms/{id}/update [post]
func UpdatePerm(c *gin.Context) {
	targetPerm := c.Value(KeyPerm).(mo.Perm)
	var permCond mo.Perm
	if err := c.Bind(&permCond); err != nil {
		global.LOG.Warn(err)
		Fail(c, errs.ErrBadRequest)
		return
	}
	permRepo, ok := Store(c).(repo.PermRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	rows := stringx.FieldsToSqlName(types.UpdatePermReq{})
	if err := permRepo.UpdatePerm(c.Request.Context(), targetPerm.Id, permCond, rows); err != nil {
		global.LOG.Warnf("update perm %v fail: %v", targetPerm.Id, err)
		Fail(c, errs.ErrBadGateway)
		return
	}
	global.LOG.Infof("update perm %v successfully", targetPerm.Id)
	Succ(c, nil)
}

// @Summary Deletes perm
// @Description Deletes a perm by perm Id
// @Tags perm
// @Param id path int true "Perm Id"
// @Success 200 "Perm deleted"
// @Router /system/perms/{id}/ [delete]
func DeletePerm(c *gin.Context) {
	targetPerm := c.Value(KeyPerm).(mo.Perm)
	permRepo, ok := Store(c).(repo.PermRepo)
	if !ok {
		global.LOG.Warn(errs.ErrStoreNotFound)
		Fail(c, errs.ErrBadGateway)
		return
	}
	if err := permRepo.DeletePerm(c.Request.Context(), targetPerm.Id); err != nil {
		global.LOG.Warnf("delete perm %v fail: %w", targetPerm.Id, err)
		Fail(c, err)
		return
	}
	global.LOG.Infof("delete perm %v successfully", targetPerm.Id)
	Succ(c, nil)
}

func GetPermServiceMid() gin.HandlerFunc {
	return func(c *gin.Context) {
		permSvc := Service(c)
		c.Set(KeyPermService, permSvc)
		c.Next()
	}
}
