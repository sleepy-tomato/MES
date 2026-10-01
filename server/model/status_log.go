package model

// StatusLog 状态变更日志
type StatusLog struct {
	BaseModel
	OrderID      uint   `gorm:"not null;index" json:"order_id"`
	FromStatus   string `gorm:"size:30" json:"from_status"`
	ToStatus     string `gorm:"size:30;not null" json:"to_status"`
	OperatedBy   uint   `gorm:"not null" json:"operated_by"`
	OperatorName string `gorm:"size:50" json:"operator_name"`
	Remark       string `gorm:"size:500" json:"remark"`
}

func (StatusLog) TableName() string {
	return "status_logs"
}
