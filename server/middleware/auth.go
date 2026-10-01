package middleware

import (
	"net/http"
	"strings"

	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// Auth JWT 鉴权中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
			c.Abort()
			return
		}

		// Bearer token
		parts := strings.SplitN(token, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "Token格式错误"})
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "Token无效或已过期"})
			c.Abort()
			return
		}

		// 回查数据库：账号被删除/停用即刻失效，角色以数据库为准（防止降权后旧 token 仍保有原权限）
		var u model.User
		if err := global.DB.Select("id", "role", "is_active", "real_name").First(&u, "id = ?", claims.UserID).Error; err != nil || !u.IsActive {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号不可用，请重新登录"})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", u.ID)
		c.Set("username", claims.Username)
		c.Set("real_name", u.RealName)
		c.Set("role", u.Role)

		c.Next()
	}
}

// RequireRole 角色权限检查中间件（第一阶段：简单 role 判断）
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "无权限"})
			c.Abort()
			return
		}

		for _, r := range roles {
			if role.(string) == r || role.(string) == "boss" { // boss 拥有所有权限
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "无权限"})
		c.Abort()
	}
}
