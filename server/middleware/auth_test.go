package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mes-server/config"
	"mes-server/global"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// 鉴权回归对照：知识库/08 安全加固清单.md（09-10 修复项是回归重点）。
// 说明：Auth 中间件在 token 验签通过后会回查 users 表（global.DB），
// 本文件只覆盖不依赖数据库的拒绝路径；"停用账号 token 失效"等
// DB 相关行为需集成测试环境，见交付报告遗留项。

const testSecret = "unit-test-secret-not-for-production"

func init() {
	gin.SetMode(gin.TestMode)
	global.CONFIG = config.Config{JWT: config.JWTConfig{Secret: testSecret, ExpireHours: -1}}
}

func performAuth(authorization string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	c.Request = req
	Auth()(c)
	return w
}

func performRequireRole(roles []string, role string, hasRole bool) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/probe", nil)
	if hasRole {
		c.Set("role", role)
	}
	h := RequireRole(roles...)
	h(c)
	return w
}

func TestAuthRejects(t *testing.T) {
	// ExpireHours=-1：utils.GenerateToken 生成的是签名合法但已过期的 token
	expired, err := utils.GenerateToken(1, "tester", "boss")
	if err != nil {
		t.Fatalf("生成过期 token 失败: %v", err)
	}
	// 用错误密钥签发的 token（模拟离线伪造密钥不匹配）
	global.CONFIG.JWT.Secret = "another-secret"
	foreign, _ := utils.GenerateToken(1, "tester", "boss")
	global.CONFIG.JWT.Secret = testSecret

	cases := []struct {
		name       string
		authHeader string
		wantCode   int
		wantMsg    string
	}{
		{"无 Authorization 头", "", http.StatusUnauthorized, "未登录"},
		{"非 Bearer 方案", "Basic dXNlcjpwYXNz", http.StatusUnauthorized, "Token格式错误"},
		{"只有 Bearer 无 token", "Bearer", http.StatusUnauthorized, "Token格式错误"},
		{"乱码 token", "Bearer not.a.jwt", http.StatusUnauthorized, "Token无效或已过期"},
		{"签名合法但已过期", "Bearer "+expired, http.StatusUnauthorized, "Token无效或已过期"},
		{"密钥不匹配的伪造 token", "Bearer "+foreign, http.StatusUnauthorized, "Token无效或已过期"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := performAuth(c.authHeader)
			if w.Code != c.wantCode {
				t.Fatalf("HTTP %d, 期望 %d（body=%s）", w.Code, c.wantCode, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), c.wantMsg) {
				t.Fatalf("响应应含 %q, got %s", c.wantMsg, w.Body.String())
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	cases := []struct {
		name    string
		roles   []string
		role    string
		hasRole bool
		want    int
	}{
		{"boss 拥有一切权限", []string{"merchandiser"}, "boss", true, http.StatusOK},
		{"列内角色放行", []string{"boss", "merchandiser"}, "merchandiser", true, http.StatusOK},
		{"列外角色拒绝", []string{"boss", "merchandiser"}, "worker", true, http.StatusForbidden},
		{"上下文无角色拒绝", []string{"boss"}, "", false, http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := performRequireRole(c.roles, c.role, c.hasRole)
			if w.Code != c.want {
				t.Fatalf("HTTP %d, 期望 %d（body=%s）", w.Code, c.want, w.Body.String())
			}
		})
	}
}
