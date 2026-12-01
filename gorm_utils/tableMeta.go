package gorm_utils

import (
	"time"

	"github.com/pkg/errors"
	"github.com/youthlin/t"
	"gitlab.3333d.vip/cg_infrastructure_platform/gaming_global_common/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var memoryCacheIns *utils.MemoryCache

func memoryCache() *utils.MemoryCache {
	if memoryCacheIns == nil {
		memoryCacheIns = utils.NewMemoryCache(time.Hour*300, 57*time.Second, 1000*time.Hour)
	}
	return memoryCacheIns
}

// TableMeta 表元信息
type TableMeta struct {
	MetaTenantSubTable bool   `gorm:"-" json:"-"` // 是否分表
	MetaTenantCode     string `gorm:"-" json:"-"` // 租户标识TenantCode
	MetaTableName      string `gorm:"-" json:"-"` // 表名
}

// CleanCache 清理缓存
func CleanCache(tableName string) {
	mc := memoryCache()
	mc.Delete(tableName)
	mc.Delete(tableName + "_am")
}

// isTableExists 判断表是否存在
func (tm *TableMeta) isTableExists(db *gorm.DB, tableName string) (exists bool, autoMigrate bool, err error) {
	mc := memoryCache()
	existsI, existsBool := mc.Get(tableName)
	autoMigrateI, autoMigrateBool := mc.Get(tableName + "_am")
	if existsBool {
		exists = existsI.(bool)
	}
	if autoMigrateBool {
		autoMigrate = autoMigrateI.(bool)
	}
	if !exists {
		exists, err = IsTableExists(db, tableName)
		if err != nil {
			return
		}
	}
	return
}

// DbInside 创建数据库(内部使用)
func (tm *TableMeta) DbInside(tb any, db *gorm.DB) (*gorm.DB, error) {
	if db == nil {
		return nil, errors.New(t.T("db不能为空"))
	}
	db.NamingStrategy = NamingStrategy{TenantCode: tm.MetaTenantCode}
	tableName := tm.TableNameInside()
	if tableName == "" {
		return nil, errors.New(t.T("表名不能为空"))
	}
	db = db.Table(tableName)
	// 是否分表
	if tm.MetaTenantSubTable {
		exists, autoMigrate, err := tm.isTableExists(db, tableName)
		if err != nil {
			return nil, err
		}
		if !exists || !autoMigrate {
			if err = db.Table(tableName).AutoMigrate(&tb); err != nil {
				err = errors.Wrap(err, tableName)
				return db, errors.Wrap(err, t.T("创建失败"))
			}
			mc := memoryCache()
			mc.Set(tableName, true)
			mc.Set(tableName+"_am", true)
		}
	}
	return db, nil
}

// AliasInside 别名
func (tm *TableMeta) AliasInside(db *gorm.DB) *gorm.DB {
	tableName := tm.TableNameInside()
	if tm.MetaTenantCode == "" {
		return db.Table("`" + tableName + "`").Session(&gorm.Session{})
	}
	return db.Table("`" + tableName + "` as `" + tm.MetaTableName + "`").Session(&gorm.Session{})
}

// TableNameInside 获取表名
func (tm *TableMeta) TableNameInside() string {
	if tm.MetaTenantSubTable {
		if tm.MetaTenantCode == "" {
			return tm.MetaTableName
		}
		return GetTableName(tm.MetaTableName, tm.MetaTenantCode)
	}
	return tm.MetaTableName
}

type NamingStrategy struct {
	schema.NamingStrategy
	TenantCode string
}

// TableName convert string to table name
func (ns NamingStrategy) TableName(_ string) string {
	return ns.TenantCode
}

type NamingStrategyPay struct {
	schema.NamingStrategy
	TenantCode   string // 租户
	PlatformCode string // 平台
}

// TableName convert string to table name
func (ns NamingStrategyPay) TableName(table string) string {
	if ns.PlatformCode != "" && ns.TenantCode != "" {
		return table + "_" + ns.PlatformCode + "_" + ns.TenantCode
	}
	if ns.TenantCode != "" {
		return table + "_" + ns.TenantCode
	}
	return table
}
