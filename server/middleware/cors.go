package middleware

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS 跨域中间件
// 前端由 nginx 同源反代，正常使用不依赖 CORS；白名单仅覆盖本地开发，
// 且不携带凭据（鉴权走 Authorization 头，不依赖 cookie）。
// 生产为同源访问无需白名单项；如未来跨域部署，在服务器侧添加真实地址。
func CORS() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	})
}
