package model

// NotificationRule 企业微信通知规则：某环节推送给哪些企微成员
// 精确到个人，WecomUserid 即企微通讯录成员账号
type NotificationRule struct {
	BaseModel
	EventKey    string `gorm:"size:50;uniqueIndex:idx_event_user" json:"event_key"`  // 环节（状态 key，如 material_ready）
	WecomUserid string `gorm:"size:64;uniqueIndex:idx_event_user" json:"wecom_userid"` // 企微成员账号
	UserName    string `gorm:"size:100" json:"user_name"`                            // 企微成员姓名（展示缓存）
}
