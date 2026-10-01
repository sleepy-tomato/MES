package model

// WecomHiddenContact 通知配置页隐藏的企微成员（非公司人员等）。
// 仅影响通知配置名单展示与推送，不动企微通讯录本身。
type WecomHiddenContact struct {
	BaseModel
	WecomUserid string `gorm:"size:64;uniqueIndex" json:"wecom_userid"`
	UserName    string `gorm:"size:100" json:"user_name"`
}

func (WecomHiddenContact) TableName() string {
	return "wecom_hidden_contacts"
}
