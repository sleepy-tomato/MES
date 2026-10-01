package initialize

import (
	"mes-server/global"
	"mes-server/model"

	"golang.org/x/crypto/bcrypt"
)

// SeedData 初始化种子数据
func SeedData() {
	db := global.DB

	// 检查是否已有数据
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		return
	}

	// 创建默认用户（3种角色）
	hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	users := []model.User{
		{Username: "admin", PasswordHash: string(hash), RealName: "管理员", Role: "boss", Phone: "13800000001"},
		{Username: "merchandiser", PasswordHash: string(hash), RealName: "跟单员", Role: "merchandiser", Phone: "13800000003"},
		{Username: "worker1", PasswordHash: string(hash), RealName: "工人张三", Role: "worker", Phone: "13800000004"},
		{Username: "worker2", PasswordHash: string(hash), RealName: "工人李四", Role: "worker", Phone: "13800000005"},
	}
	db.Create(&users)

	// 创建示例客户
	customers := []model.Customer{
		{Name: "广州纺织有限公司", Contact: "陈总", Phone: "13900000001"},
		{Name: "深圳服装有限公司", Contact: "李经理", Phone: "13900000002"},
	}
	db.Create(&customers)

	global.LOG.Info("种子数据初始化完成")
}
