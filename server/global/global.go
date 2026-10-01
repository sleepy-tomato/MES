package global

import (
	"mes-server/config"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	// CONFIG 全局配置
	CONFIG config.Config
	// DB 全局数据库连接
	DB *gorm.DB
	// LOG 全局日志
	LOG *zap.Logger
	// Version 版本号，编译时由 -ldflags "-X mes-server/global.Version=..." 注入 git 描述（默认 dev）
	Version = "dev"
)
