package stringx

import (
	"fmt"
	"reflect"
	"strings"
)

// convert golang struct fields into []string.
// eg. `field_name`
func FieldsToSqlName(in any) (res []string) {
	v := reflect.ValueOf(in)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	typ := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := typ.Field(i)
		// step into recursion if custom struct type.
		if field.Type.Kind() == reflect.Struct &&
			field.Type.Name() != "NullBool" &&
			field.Type.Name() != "NullByte" &&
			field.Type.Name() != "NullFloat64" &&
			field.Type.Name() != "NullInt" &&
			field.Type.Name() != "NullInt16" &&
			field.Type.Name() != "NullInt32" &&
			field.Type.Name() != "NullInt64" &&
			field.Type.Name() != "NullString" &&
			field.Type.Name() != "NullTime" &&
			field.Type.Name() != "Time" {
			subFields := FieldsToSqlName(v.FieldByIndex([]int{i}).Interface())
			res = append(res, subFields...)
			continue
		}

		sqlName := SnakeFormat(field.Name)
		res = append(res, fmt.Sprintf("%s", sqlName))
	}
	return res
}

func FieldsToSnakeFormat(li []string) (res []string) {
	res = make([]string, len(li))
	for i := 0; i < len(li); i++ {
		res[i] = SnakeFormat(li[i])
	}
	return res
}

// Like name= ?
func RowsWithPlaceHolder(rows []string) string {
	return strings.Join(rows, "=?,") + "=?"
}

// Like :name
func NamedRows(rows []string) string {
	rowLen := len(rows)
	var builder strings.Builder
	for i, v := range rows {
		if i == rowLen-1 {
			break
		}
		builder.WriteString(fmt.Sprintf(":%v, ", v))
	}
	builder.WriteString(fmt.Sprintf(":%v ", rows[rowLen-1]))
	return builder.String()
}

// Like name= :name
func RowsWithNamed(rows []string) string {
	rowLen := len(rows)
	var builder strings.Builder
	for i, v := range rows {
		if i == rowLen-1 {
			break
		}
		builder.WriteString(fmt.Sprintf("%v= :%v, ", v, v))
	}
	builder.WriteString(fmt.Sprintf("%v= :%v ", rows[rowLen-1], rows[rowLen-1]))
	return builder.String()
}

func Remove(ss []string, strs ...string) (res []string) {
	res = append([]string(nil), ss...)
	for _, target := range strs {
		for i, v := range res {
			if target == v {
				res = append(res[0:i], res[i+1:]...)
			}
		}
	}
	return res
}

// e.g: HelloWorldWujimaster -> hello_world_wujimaster
// e.g: Load01 -> load01
// e.g: UserId -> user_id
func SnakeFormat(fieldName string) (sqlName string) {
	sqlBuilder := []string{}
	bs := []byte(fieldName)
	for i, b := range bs {
		if i == 0 {
			sqlBuilder = append(sqlBuilder, strings.ToLower(string(b)))
			continue
		}
		if b >= '0' && b <= '9' {
			sqlBuilder = append(sqlBuilder, string(b))
			continue
		}
		if string(b) == strings.ToUpper(string(b)) {
			tmp := fmt.Sprintf("_%v", strings.ToLower(string(b)))
			sqlBuilder = append(sqlBuilder, tmp)
			continue
		}
		sqlBuilder = append(sqlBuilder, string(b))
	}
	return strings.Join(sqlBuilder, "")
}
