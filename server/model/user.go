package model

// User 用户/员工
type User struct {
	BaseModel
	Username     string `gorm:"size:50;uniqueIndex;not null" json:"username"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	RealName     string `gorm:"size:50;not null" json:"real_name"`
	Role         string `gorm:"size:20;not null;default:worker" json:"role"` // boss/merchandiser/worker
	Phone        string `gorm:"size:20" json:"phone"`
	IsActive     bool   `gorm:"not null;default:true" json:"is_active"`
}

func (User) TableName() string {
	return "users"
}
