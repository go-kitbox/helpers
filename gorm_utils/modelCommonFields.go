package gorm_utils

import (
	"time"

	"gorm.io/gorm"
)

// AutoIncrementId 主键
type AutoIncrementId struct {
	ID int64 `gorm:"column:id;type:bigint unsigned;primaryKey;autoIncrement;comment:ID" json:"id"` // ID
}

// CreateTimeAt 创建时间
type CreateTimeAt struct {
	CreatedAt *time.Time `gorm:"column:created_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3);index:created_idx;comment:创建时间;" json:"createdAt"` // 创建时间
}

// CreateUpdateTimeAt 创建、更新时间
type CreateUpdateTimeAt struct {
	CreatedAt *time.Time `gorm:"column:created_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3);index:created_idx;comment:创建时间;" json:"createdAt"`              // 创建时间
	UpdatedAt *time.Time `gorm:"column:updated_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3);comment:最后更新;" json:"updatedAt"` // 最后更新时间
}

// CreateUpdateDeleteTimeAt 创建、更新、删除时间
type CreateUpdateDeleteTimeAt struct {
	CreatedAt *time.Time     `gorm:"column:created_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3);index:created_idx;comment:创建时间;" json:"createdAt"`              // 创建时间
	UpdatedAt *time.Time     `gorm:"column:updated_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3);comment:最后更新;" json:"updatedAt"` // 最后更新时间
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamp(3);index:deleted_idx;comment:删除时间;" json:"-"`                                                   // 删除时间
}

// CreateDeleteTimeAt 创建、删除时间
type CreateDeleteTimeAt struct {
	CreatedAt *time.Time     `gorm:"column:created_at;type:timestamp(3);default:CURRENT_TIMESTAMP(3);index:created_idx;comment:创建时间;" json:"createdAt"` // 创建时间
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamp(3);index:deleted_idx;comment:删除时间;" json:"-"`                                      // 删除时间
}
