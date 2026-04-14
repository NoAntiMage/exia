package impl

import (
	"exia/pkg/reflectx"
	"exia/types"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

func addWhere(d *gorm.DB, cond types.WhereCond) (newDb *gorm.DB, err error) {
	if cond.Field == "" || strings.ContainsAny(cond.Field, ";'\"\\") {
		err = fmt.Errorf("invalid field")
		return d, err
	}
	var stmt string
	switch cond.Op {
	case types.OpEq:
		stmt = fmt.Sprintf("%v = ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpNe:
		stmt = fmt.Sprintf("%v != ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpGe:
		stmt = fmt.Sprintf("%v >= ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpGt:
		stmt = fmt.Sprintf("%v > ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpLe:
		stmt = fmt.Sprintf("%v <= ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpLt:
		stmt = fmt.Sprintf("%v < ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpLike:
		val, ok := cond.Value.(string)
		if !ok {
			return d, fmt.Errorf("value under op `like` must be string")
		}
		stmt = fmt.Sprintf("%v like ?", cond.Field)
		v := "%" + val + "%"
		newDb = d.Where(stmt, v)
	case types.OpIn:
		if !reflectx.IsSliceArray(cond.Value) {
			return d, fmt.Errorf("value under op `in` must be slice")
		}
		stmt = fmt.Sprintf("%v in ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	case types.OpNotIn:
		if !reflectx.IsSliceArray(cond.Value) {
			return d, fmt.Errorf("value under op `not in` must be slice")
		}
		stmt = fmt.Sprintf("%v not in ?", cond.Field)
		newDb = d.Where(stmt, cond.Value)
	default:
		return d, fmt.Errorf("no type match.")
	}
	return newDb, nil
}

func addGroupBy(d *gorm.DB, cond types.GroupCond) (newDb *gorm.DB, err error) {

	if len(cond.GroupField) == 0 {
		return d, fmt.Errorf("groupField must not be null")
	}
	if len(cond.AggList) == 0 {
		return d, fmt.Errorf("aggList must not be null")
	}

	for _, field := range cond.GroupField {
		if field == "" || strings.ContainsAny(field, ";'\"\\") {
			return d, fmt.Errorf("invalid gorup field: %s", field)
		}
	}

	var selectParts []string
	selectParts = append(selectParts, cond.GroupField...)

	for _, agg := range cond.AggList {
		switch agg.Func {
		case types.AggCount, types.AggSum, types.AggMax, types.AggMin, types.AggAvg:
			selectParts = append(selectParts, fmt.Sprintf("%s(%s) AS %s", agg.Func, agg.Field, agg.Alias))
		default:
			return d, fmt.Errorf("type not supported", agg.Func)
		}
	}
	selectSql := strings.Join(selectParts, ", ")
	newDb = d.Select(selectSql)

	groupSql := strings.Join(cond.GroupField, ", ")
	newDb = newDb.Group(groupSql)

	for _, having := range cond.HavingConds {
		stmt, val, err := parseHavingOp(having)
		if err != nil {
			return d, err
		}
		newDb = newDb.Having(stmt, val)
	}
	return newDb, nil
}

func parseHavingOp(cond types.WhereCond) (stmt string, value any, error error) {
	field := cond.Field
	op := cond.Op
	val := cond.Value

	switch op {
	case types.OpEq:
		return fmt.Sprintf("%s = ?", field), val, nil
	case types.OpNe:
		return fmt.Sprintf("%s != ?", field), val, nil
	case types.OpGt:
		return fmt.Sprintf("%s > ?", field), val, nil
	case types.OpLt:
		return fmt.Sprintf("%s < ?", field), val, nil
	case types.OpGe:
		return fmt.Sprintf("%s >= ?", field), val, nil
	case types.OpLe:
		return fmt.Sprintf("%s <= ?", field), val, nil

	// like / in / nin 不建议在 having 中使用，这里禁用
	case types.OpLike, types.OpIn, types.OpNotIn:
		return "", nil, fmt.Errorf("op not supported", op)

	default:
		return "", nil, fmt.Errorf("op not supported: %s", op)
	}
}

func addPagination(d *gorm.DB, cond types.PageQuery) (newDb *gorm.DB) {
	pageNum := cond.PageNum
	pageSize := cond.PageSize

	if cond.PageNum < 1 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	if pageSize > 100 {
		pageSize = 100
	}
	offset := (pageNum - 1) * pageSize

	newDb = d.Limit(pageSize).Offset(offset)
	return newDb
}

func addOrderBy(d *gorm.DB, cond types.OrderBy) (newDb *gorm.DB, err error) {
	newDb = d
	orderDirection := types.Asc
	if cond.Desc {
		orderDirection = types.Desc
	}

	orderColumn := "id"
	if cond.SortBy != "" {
		orderColumn = cond.SortBy
	}

	if strings.ContainsAny(orderColumn, ";'\"\\") {
		err = fmt.Errorf("invalid field")
		return d, err
	}

	if orderColumn != "" {
		newDb = newDb.Order(orderColumn + " " + string(orderDirection))
	}

	return
}
