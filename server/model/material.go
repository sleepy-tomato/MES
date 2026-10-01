package model

// Material 产品材料
type Material struct {
	BaseModel
	Name   string `gorm:"size:100;not null" json:"name"`
	Spec   string `gorm:"size:100;default:''" json:"spec"`
	Remark string `gorm:"size:200" json:"remark"`
}

func (Material) TableName() string {
	return "materials"
}
