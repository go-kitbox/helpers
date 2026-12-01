package gorm_utils

import (
	"fmt"
	"strings"

	"gorm.io/gen/field"
	"gorm.io/gorm"
)

// GetFields 获取字段
func GetFields(tableName, fields string) (res []field.Expr) {
	for _, i := range strings.Split(fields, ",") {
		res = append(res, field.NewString(tableName, i))
	}
	return
}

// GetTableName 获取表名
func GetTableName(tableName, tenantCode string) string {
	if tableName == "" {
		panic("tableName can not be empty")
	}
	return fmt.Sprintf("%s_%s", tableName, tenantCode)
}

// IsTableExists 检查表是否存在
func IsTableExists(db *gorm.DB, tableName string) (bool, error) {
	var result int
	query := fmt.Sprintf("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = '%s'", tableName)
	if err := db.Raw(query).Scan(&result).Error; err != nil {
		return false, err
	}
	return result > 0, nil
}

// GetOrder 字段排序
func GetOrder(table, orderBy string, reverse bool) field.Expr {
	key := field.NewField(table, orderBy)
	if !reverse {
		return key
	}
	return key.Desc()
}
