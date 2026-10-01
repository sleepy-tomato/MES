package core

import (
	"fmt"
	"strings"

	"mes-server/global"

	"github.com/spf13/viper"
)

// InitViper 初始化 Viper 配置读取
func InitViper() {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")

	// 读取环境变量覆盖（嵌套键需要 replacer 才能被 JWT_SECRET 之类的环境变量覆盖）
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("读取配置文件失败: %w", err))
	}

	if err := v.Unmarshal(&global.CONFIG); err != nil {
		panic(fmt.Errorf("解析配置文件失败: %w", err))
	}

	// 监听配置文件变更（可选热加载）
	v.WatchConfig()
}
