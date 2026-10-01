package core

import (
	"fmt"
	"net/http"
	"time"

	"mes-server/global"
	"mes-server/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// InitServer 初始化 Gin 服务器
func InitServer() *gin.Engine {
	mode := global.CONFIG.Server.Mode
	gin.SetMode(mode)

	r := gin.New()

	// 中间件注册
	r.Use(middleware.Logger()) // Zap 日志中间件
	r.Use(middleware.CORS())   // 跨域
	r.Use(gin.Recovery())      // panic 恢复

	// 限制请求体大小，防止超大 body 拖垮服务（与 nginx client_max_body_size 对齐）
	r.Use(func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 110<<20)
		}
		c.Next()
	})

	// 静态文件服务（上传文件访问）
	r.Static("/uploads", global.CONFIG.Upload.Path)

	// 健康检查（部署后 curl /health 核对 version，确认线上=目标版本）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"version": global.Version,
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	return r
}

// RunServer 启动服务器（显式超时配置，防慢速连接占用资源）
func RunServer(r *gin.Engine) {
	addr := fmt.Sprintf(":%s", global.CONFIG.Server.Port)
	global.LOG.Info("服务器启动", zap.String("port", global.CONFIG.Server.Port))

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadTimeout:       30 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		global.LOG.Fatal("服务器启动失败", zap.Error(err))
	}
}
