package core

import (
	"os"

	"mes-server/global"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// InitZap 初始化 Zap 结构化日志
func InitZap() {
	level := zap.NewAtomicLevel()
	switch global.CONFIG.Log.Level {
	case "debug":
		level.SetLevel(zapcore.DebugLevel)
	case "info":
		level.SetLevel(zapcore.InfoLevel)
	case "warn":
		level.SetLevel(zapcore.WarnLevel)
	case "error":
		level.SetLevel(zapcore.ErrorLevel)
	default:
		level.SetLevel(zapcore.InfoLevel)
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	core := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(encoderConfig),
			zapcore.AddSync(os.Stdout),
			level,
		),
	)

	global.LOG = zap.New(core, zap.AddCaller())
}
