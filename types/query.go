package types

import "gorm.io/gorm"

type OrderBy struct {
	SortBy string
	Desc   bool
}

type Direction string

const (
	Asc  Direction = "ASC"
	Desc Direction = "DESC"
)

type PageQuery struct {
	PageNum  int
	PageSize int
}

type AggFunc string

const (
	AggCount AggFunc = "COUNT"
	AggSum   AggFunc = "SUM"
	AggMax   AggFunc = "MAX"
	AggMin   AggFunc = "MIN"
	AggAvg   AggFunc = "AVG"
)

type Op string

const (
	OpEq    Op = "eq"
	OpNe    Op = "ne"
	OpGt    Op = "gt"
	OpLt    Op = "lt"
	OpGe    Op = "ge"
	OpLe    Op = "le"
	OpLike  Op = "like"
	OpIn    Op = "in"
	OpNotIn Op = "nin"
)

type WhereCond struct {
	Field string
	Op    Op
	Value any
}

type AggItem struct {
	Func  AggFunc
	Field string
	Alias string
}

type GroupCond struct {
	GroupField  []string
	AggList     []AggItem
	HavingConds []WhereCond
}

type DbOpt func(*gorm.DB) *gorm.DB
