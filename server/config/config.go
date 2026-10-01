package config

// ServerConfig 服务器配置
type ServerConfig struct {
	Port        string `mapstructure:"port"`
	Mode        string `mapstructure:"mode"`
	PublicURL   string `mapstructure:"public_url"`
	FrontendDir string `mapstructure:"frontend_dir"`
}

// DBConfig 数据库配置
type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
	Timezone string `mapstructure:"timezone"`
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// UploadConfig 上传配置
type UploadConfig struct {
	Path    string `mapstructure:"path"`
	MaxSize int    `mapstructure:"max_size"`
}

// WeComConfig 企业微信通知配置
type WeComConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	CorpID         string `mapstructure:"corp_id"`
	AgentID        int    `mapstructure:"agent_id"`
	Secret         string `mapstructure:"secret"`
	ToUser         string `mapstructure:"to_user"`         // @all 或 userid1|userid2
	BaseURL        string `mapstructure:"base_url"`        // 通知卡片里订单链接的前缀
	CallbackToken  string `mapstructure:"callback_token"`  // 接收消息服务器 Token（仅用于通过后台 URL 校验）
	CallbackAESKey string `mapstructure:"callback_aes_key"` // 接收消息服务器 EncodingAESKey
}

// Config 总配置
type Config struct {
	Server ServerConfig `mapstructure:"server"`
	DB     DBConfig     `mapstructure:"db"`
	JWT    JWTConfig    `mapstructure:"jwt"`
	Log    LogConfig    `mapstructure:"log"`
	Upload UploadConfig `mapstructure:"upload"`
	WeCom  WeComConfig  `mapstructure:"wecom"`
}
