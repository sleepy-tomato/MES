package v1

import (
	"fmt"
	"sync"
	"time"

	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// AuthAPI 认证相关 API
type AuthAPI struct{}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ========== 登录防爆破限流（内存版，按 用户名+IP 维度） ==========

const (
	loginMaxFails    = 5     // 连续失败次数上限
	loginLockMinutes = 15    // 锁定时长
	loginLimiterCap  = 10000 // 防止 map 无限增长
)

type loginAttempt struct {
	fails     int
	lockUntil time.Time
}

var loginLimiter = struct {
	sync.Mutex
	m map[string]loginAttempt
}{m: make(map[string]loginAttempt)}

func loginLimitKey(username, ip string) string {
	return username + "|" + ip
}

func loginLocked(key string) (bool, time.Time) {
	loginLimiter.Lock()
	defer loginLimiter.Unlock()
	a, ok := loginLimiter.m[key]
	if !ok {
		return false, time.Time{}
	}
	if a.lockUntil.IsZero() {
		return false, time.Time{} // 仅记录了失败次数，尚未锁定（保留计数继续累计）
	}
	if a.lockUntil.After(time.Now()) {
		return true, a.lockUntil
	}
	// 锁定已过期，清理记录
	delete(loginLimiter.m, key)
	return false, time.Time{}
}

func loginRecordFail(key string) {
	loginLimiter.Lock()
	defer loginLimiter.Unlock()
	if len(loginLimiter.m) >= loginLimiterCap {
		loginLimiter.m = make(map[string]loginAttempt)
	}
	a := loginLimiter.m[key]
	a.fails++
	if a.fails >= loginMaxFails {
		a.lockUntil = time.Now().Add(loginLockMinutes * time.Minute)
		a.fails = 0
		global.LOG.Warn("登录连续失败已锁定", zap.String("key", key), zap.Int("lock_minutes", loginLockMinutes))
	}
	loginLimiter.m[key] = a
}

func loginRecordSuccess(key string) {
	loginLimiter.Lock()
	defer loginLimiter.Unlock()
	delete(loginLimiter.m, key)
}

// Login 用户登录
func (a *AuthAPI) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请输入用户名和密码")
		return
	}

	key := loginLimitKey(req.Username, c.ClientIP())
	if locked, until := loginLocked(key); locked {
		utils.Error(c, 429, fmt.Sprintf("尝试次数过多，账号已临时锁定，请 %d 分钟后再试", int(time.Until(until).Minutes())+1))
		return
	}

	// 查询用户
	var user model.User
	if err := global.DB.Where("username = ? AND is_active = ?", req.Username, true).First(&user).Error; err != nil {
		loginRecordFail(key)
		utils.Error(c, 401, "用户名或密码错误")
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		loginRecordFail(key)
		utils.Error(c, 401, "用户名或密码错误")
		return
	}

	loginRecordSuccess(key)

	// 生成 Token
	token, err := utils.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		utils.Error(c, 500, "Token生成失败")
		return
	}

	utils.Success(c, gin.H{
		"token":     token,
		"user_id":   user.ID,
		"username":  user.Username,
		"real_name": user.RealName,
		"role":      user.Role,
	})
}

// Me 获取当前用户信息
func (a *AuthAPI) Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Error(c, 401, "未登录")
		return
	}

	var user model.User
	if err := global.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}

	utils.Success(c, gin.H{
		"user_id":   user.ID,
		"username":  user.Username,
		"real_name": user.RealName,
		"role":      user.Role,
		"phone":     user.Phone,
	})
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword 修改密码
func (a *AuthAPI) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		utils.Error(c, 401, "未登录")
		return
	}

	var user model.User
	if err := global.DB.First(&user, userID).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		utils.Error(c, 400, "原密码错误")
		return
	}

	// 加密新密码
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, 500, "密码加密失败")
		return
	}
	if err := global.DB.Model(&user).Update("password_hash", string(hash)).Error; err != nil {
		utils.Error(c, 500, "密码更新失败")
		return
	}

	utils.Success(c, nil)
}
