package model

// OrderSeq 订单号日序列 — 用于原子生成 YYYYMMDD-XXX 格式的订单号
type OrderSeq struct {
	Date string `gorm:"size:10;uniqueIndex;not null" json:"date"` // 日期 YYYYMMDD
	Seq  int    `gorm:"not null;default:0" json:"seq"`            // 当天序号
}

func (OrderSeq) TableName() string {
	return "order_seqs"
}
