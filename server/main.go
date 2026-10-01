package main

import (
	"mes-server/core"
	"mes-server/global"
	"mes-server/initialize"
	"mes-server/router"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/gin-gonic/gin"
)

func main() {
	// 0. 确保文件权限不受 umask 影响（仅 Unix/Linux，Docker 容器默认 umask=027 会导致 nginx 403）
	if runtime.GOOS != "windows" {
		syscall.Umask(0)
	}
	// 1. 读取配置
	core.InitViper()

	// JWT 密钥安全校验：空值或已知默认值拒绝启动，防止弱密钥上线
	switch global.CONFIG.JWT.Secret {
	case "", "mes-jwt-secret-change-in-production", "mes-jwt-secret-key-change-in-production":
		panic("JWT secret 未配置或仍为默认值，拒绝启动")
	}

	// 2. 初始化日志
	core.InitZap()
	global.LOG.Info("MES 印花生产管理系统启动中...")

	// 3. 连接数据库
	initialize.InitGorm()

	// 4. 创建 Gin 服务器
	r := core.InitServer()

	// 5. 注册路由
	router.InitRouter(r)

	// 6. 前端静态文件 + SPA fallback
	distDir := global.CONFIG.Server.FrontendDir
	if distDir == "" {
		distDir, _ = filepath.Abs("../web/dist")
	}
	r.Static("/assets", filepath.Join(distDir, "assets"))
	r.StaticFile("/favicon.ico", filepath.Join(distDir, "favicon.ico"))
	r.NoRoute(func(c *gin.Context) {
		c.File(filepath.Join(distDir, "index.html"))
	})

	// 7. 启动服务器
	core.RunServer(r)
}
