package model

// Customer 客户
type Customer struct {
	BaseModel
	Name        string `gorm:"size:100;not null" json:"name"`
	Contact     string `gorm:"size:50" json:"contact"`
	Phone       string `gorm:"size:30" json:"phone"`
	Preferences string `gorm:"size:500;default:''" json:"preferences"`
	Notes       string `gorm:"type:text" json:"notes"`
}

func (Customer) TableName() string {
	return "customers"
}
