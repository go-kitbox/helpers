package gorm_utils

import (
	"strings"

	"github.com/pkg/errors"
	"github.com/youthlin/t"
	"gorm.io/gorm"
)

// Argument  参数
type Argument interface {
	Validate() error
}

type Query interface {
	Argument
	Scope(db *gorm.DB) *gorm.DB
	ScopeWithoutOffsetLimit(db *gorm.DB) *gorm.DB
}

type ScopeSpec struct {
	Offset, Limit, Order, Query bool
}

type Sorts string

// Order 排序
func (s Sorts) Order() string {
	split := strings.Split(string(s), ",")
	to := make([]string, len(split))
	for i := range split {
		to[i] = strings.Trim(split[i], `""`)
		to[i] = strings.TrimSpace(to[i])
		if len(to[i]) > 1 {
			if to[i][:1] == "-" {
				to[i] = to[i][1:] + " desc"
			} else {
				to[i] = to[i] + " asc"
			}
		}
	}
	return strings.Join(to, ",")
}

// ListArgument 表格查询参数
type ListArgument struct {
	Start       int32  `json:"start"` // 起点,从0开始
	Limit       int32  `json:"limit"` // 数量上限,0表示不限制
	Query       Query  `json:"query"` // 查询条件
	Sorts       Sorts  `json:"sorts"` // 排序字符串
	DefaultSort string `json:"-"`     // 默认排序

	PrevToken      string `json:"prev_token"` // 上一页token
	NextToken      string `json:"next_token"` // 下一页token
	OrderFieldName string `json:"field"`      // 字段
}

// ScopeWithoutOffsetLimit 作用
func (a ListArgument) ScopeWithoutOffsetLimit(db *gorm.DB) *gorm.DB {
	return a.ScopeGeneric(db, ScopeSpec{
		Offset: false,
		Limit:  false,
		Order:  true,
		Query:  true,
	})
}

// Scope 作用
func (a ListArgument) Scope(db *gorm.DB) *gorm.DB {
	return a.ScopeGeneric(db, ScopeSpec{
		Offset: true,
		Limit:  true,
		Order:  true,
		Query:  true,
	})
}

// ScopeGeneric 通用
func (a ListArgument) ScopeGeneric(db *gorm.DB, spec ScopeSpec) *gorm.DB {
	if spec.Offset {
		if a.Start >= 10 && a.OrderFieldName != "" && (a.PrevToken != "" || a.NextToken != "") {
			if a.Sorts != "" && a.Sorts[:1] == "-" {
				if a.NextToken != "" {
					db = db.Where(a.OrderFieldName+" < ?", a.NextToken)
				} else {
					db = db.Where(a.OrderFieldName+" > ?", a.PrevToken)
				}
			} else {
				if a.NextToken != "" {
					db = db.Where(a.OrderFieldName+" > ?", a.NextToken)
				} else {
					db = db.Where(a.OrderFieldName+"  < ?", a.PrevToken)
				}
			}
		} else //  if a.PrevToken == "" && a.NextToken == "" && a.OrderFieldName == ""
		{
			db = db.Offset(int(a.Start))
		}
	}

	if spec.Limit {
		if a.Limit > 0 {
			db = db.Limit(int(a.Limit))
		}
	}

	if spec.Order {
		orderStr := a.Sorts.Order()
		if orderStr != "" {
			db = db.Order(orderStr)
		} else if a.DefaultSort != "" {
			db = db.Order(a.DefaultSort)
		}
	}

	if spec.Query {
		if a.Query != nil {
			a.Query.Scope(db)
		}
	}

	return db
}

// Validate 校验
func (a ListArgument) Validate() error {
	if a.Start < 0 {
		return errors.New(t.T("分页开始Start必须 >= 0"))
	}

	if a.Limit <= 0 {
		return errors.New(t.T("分页数量Limit必须 > 0"))
	}

	if a.Query != nil {
		if argument, ok := a.Query.(Argument); ok {
			if err := argument.Validate(); err != nil {
				return errors.Wrap(err, t.T("查询条件校验失败"))
			}
		}
	}
	return nil
}
