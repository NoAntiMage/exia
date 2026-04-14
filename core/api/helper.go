package api

import (
	"exia/core/api/types"
	typ "exia/types"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func Succ(c *gin.Context, in interface{}) {
	code := 200
	resp := types.Resp{
		Message: "ok",
	}
	if in == nil {
		resp.Data = struct{}{}
		c.JSON(code, resp)
		return
	}
	if reflect.TypeOf(in).Kind() == reflect.Ptr {
		in = reflect.ValueOf(in).Elem()
	}
	switch reflect.TypeOf(in).Kind() {
	case reflect.Slice, reflect.Array:
		resp.Data = types.ArrayData{
			Rows: in,
		}
	case reflect.Struct, reflect.Map:
		resp.Data = in
	default:
		resp.Status = 1
		resp.Message = "undefined type"
		resp.Data = struct {
			Resp any
		}{
			Resp: in,
		}
	}
	c.JSON(code, resp)
}

func Fail(c *gin.Context, err error) {
	code := 200
	resp := types.Resp{
		Message: err.Error(),
		Status:  -1,
	}
	c.JSON(code, resp)
}

func ParsePageQuery(c *gin.Context) (q typ.PageQuery) {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(c.Query("perPage"))
	if err != nil || perPage < 1 || perPage > 50 {
		perPage = 10
	}
	q.PageNum = page
	q.PageSize = perPage

	return q
}

func ParseQueryIds(query string) (ids []int, err error) {
	strs := strings.Split(query, ",")
	ids = make([]int, len(strs))
	for i, s := range strs {
		var id int64
		id, err = strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		ids[i] = int(id)
	}
	return ids, nil
}
