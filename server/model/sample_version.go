package model

import (
	"time"

	"gorm.io/gorm"
)

// SampleVersion 打样版本
type SampleVersion struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	OrderID     uint           `gorm:"not null;index" json:"order_id"`
	Order       *ProductionOrder `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Version     int            `gorm:"not null" json:"version"`
	Images      []string       `gorm:"type:text;serializer:json;default:'[]'" json:"images"` // JSON array of file paths
	Status      string         `gorm:"size:20;not null;default:pending" json:"status"` // pending/approved/rejected
	Machine     string         `gorm:"size:100" json:"machine"`                        // 数码打印机
	Temperature string         `gorm:"size:50" json:"temperature"`                     // 温度
	Speed       string         `gorm:"size:50" json:"speed"`                           // 转速
	Pressure    bool           `gorm:"default:false" json:"pressure"`                  // 是否加压
	ConfirmedBy *uint          `json:"confirmed_by"`
	ConfirmedAt *time.Time     `json:"confirmed_at"`
}

func (SampleVersion) TableName() string {
	return "sample_versions"
}
