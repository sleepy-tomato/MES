package initialize

import (
	"fmt"

	"mes-server/global"
	"mes-server/model"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitGorm 初始化 GORM 数据库连接
func InitGorm() {
	cfg := global.CONFIG.DB
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode, cfg.Timezone)

	var err error
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		// 迁移时不创建外键约束：存量数据（如 machine_id=0）会导致建约束失败，
		// 关联查询 Preload 不依赖真实外键
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		global.LOG.Fatal("数据库连接失败", zap.Error(err))
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		global.LOG.Fatal("获取数据库连接池失败", zap.Error(err))
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	global.DB = db
	global.LOG.Info("数据库连接成功")

	// 自动建表
	AutoMigrate()
}

// AutoMigrate 自动迁移所有模型
func AutoMigrate() {
	err := global.DB.AutoMigrate(
		&model.User{},
		&model.Customer{},
		&model.ProductionOrder{},
		&model.SampleVersion{},
		&model.StatusLog{},
		&model.OrderSeq{},
		&model.Machine{},
		&model.Material{},
		&model.NotificationRule{},
		&model.WecomHiddenContact{},
	)
	if err != nil {
		global.LOG.Fatal("数据库迁移失败", zap.Error(err))
	}
	global.LOG.Info("数据库迁移完成")

	// 种子数据
	SeedData()
}
