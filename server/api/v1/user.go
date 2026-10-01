package v1

import (
	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserAPI struct{}

// List 用户列表
func (a *UserAPI) List(c *gin.Context) {
	var req utils.PageRequest
	c.ShouldBindQuery(&req)
	page, pageSize := utils.GetPage(req.Page, req.PageSize)

	var total int64
	var list []model.User

	query := global.DB.Model(&model.User{})
	if req.Keyword != "" {
		kw := "%" + utils.EscapeLike(req.Keyword) + "%"
		query = query.Where("username LIKE ? OR real_name LIKE ? OR phone LIKE ?",
			kw, kw, kw)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	utils.Success(c, utils.PageResponse{List: list, Total: total, Page: page, PageSize: pageSize})
}

// Get 用户详情
func (a *UserAPI) Get(c *gin.Context) {
	var user model.User
	if err := global.DB.First(&user, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}
	utils.Success(c, user)
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	RealName string `json:"real_name" binding:"required"`
	Role     string `json:"role" binding:"required"`
	Phone    string `json:"phone"`
}

// Create 创建用户
func (a *UserAPI) Create(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请完整填写用户名、密码、姓名和角色")
		return
	}

	// 验证角色
	if req.Role != "boss" && req.Role != "merchandiser" && req.Role != "worker" {
		utils.BadRequest(c, "角色必须为 boss、merchandiser 或 worker")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, 500, "密码加密失败")
		return
	}
	user := model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		RealName:     req.RealName,
		Role:         req.Role,
		Phone:        req.Phone,
		IsActive:     true,
	}

	if err := global.DB.Create(&user).Error; err != nil {
		global.LOG.Error("创建用户失败", zap.String("username", req.Username), zap.Error(err))
		utils.Error(c, 500, "创建失败，用户名可能已存在")
		return
	}
	utils.Created(c, user)
}

// Update 更新用户（白名单字段）
func (a *UserAPI) Update(c *gin.Context) {
	var user model.User
	if err := global.DB.First(&user, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}

	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	// 白名单字段
	allowedFields := map[string]bool{
		"real_name": true, "role": true, "phone": true, "is_active": true,
	}
	updates := map[string]interface{}{}
	for k, v := range input {
		if allowedFields[k] {
			updates[k] = v
		}
	}

	// 角色取值校验，防止写入任意字符串破坏 RequireRole 判定
	if r, ok := updates["role"]; ok {
		rs, _ := r.(string)
		if rs != "boss" && rs != "merchandiser" && rs != "worker" {
			utils.BadRequest(c, "角色必须为 boss、merchandiser 或 worker")
			return
		}
	}

	// 最后一个 boss 保护：降级/停用后系统必须仍有一个启用的 boss
	if user.Role == "boss" {
		demoting := false
		if r, ok := updates["role"]; ok {
			rs, _ := r.(string)
			demoting = rs != "boss"
		}
		if deactivating, ok := updates["is_active"].(bool); ok && !deactivating {
			demoting = true
		}
		if demoting && !hasOtherActiveBoss(user.ID) {
			utils.BadRequest(c, "系统至少需要保留一个启用的管理员账号")
			return
		}
	}

	// 如果包含密码，加密后存到 password_hash
	if pwd, ok := input["password"]; ok {
		pwdStr, valid := pwd.(string)
		if valid && pwdStr != "" {
			hash, err := bcrypt.GenerateFromPassword([]byte(pwdStr), bcrypt.DefaultCost)
			if err != nil {
				utils.Error(c, 500, "密码加密失败")
				return
			}
			updates["password_hash"] = string(hash)
		}
	}

	if len(updates) == 0 {
		utils.BadRequest(c, "没有可更新的字段")
		return
	}

	if err := global.DB.Model(&user).Updates(updates).Error; err != nil {
		global.LOG.Error("更新用户失败", zap.Uint("user_id", user.ID), zap.Error(err))
		utils.Error(c, 500, "更新失败，请重试")
		return
	}
	utils.Success(c, user)
}

// Delete 删除用户（软删除：停用）
func (a *UserAPI) Delete(c *gin.Context) {
	var user model.User
	if err := global.DB.First(&user, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}

	// 最后一个 boss 保护
	if user.Role == "boss" && user.IsActive && !hasOtherActiveBoss(user.ID) {
		utils.BadRequest(c, "系统至少需要保留一个启用的管理员账号")
		return
	}

	result := global.DB.Model(&user).Update("is_active", false)
	if result.Error != nil {
		global.LOG.Error("停用用户失败", zap.Uint("user_id", user.ID), zap.Error(result.Error))
		utils.Error(c, 500, "停用失败，请重试")
		return
	}
	utils.Success(c, nil)
}

// ForceDelete 永久删除用户
func (a *UserAPI) ForceDelete(c *gin.Context) {
	var user model.User
	if err := global.DB.Unscoped().First(&user, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "用户不存在")
		return
	}

	// 最后一个 boss 保护
	if user.Role == "boss" && user.IsActive && !hasOtherActiveBoss(user.ID) {
		utils.BadRequest(c, "系统至少需要保留一个启用的管理员账号")
		return
	}

	result := global.DB.Unscoped().Delete(&model.User{}, "id = ?", user.ID)
	if result.Error != nil {
		global.LOG.Error("永久删除用户失败", zap.Uint("user_id", user.ID), zap.Error(result.Error))
		utils.Error(c, 500, "删除失败，请重试")
		return
	}
	if result.RowsAffected == 0 {
		utils.Error(c, 404, "用户不存在")
		return
	}
	utils.Success(c, nil)
}

// hasOtherActiveBoss 是否存在目标用户之外的其他启用 boss
func hasOtherActiveBoss(userID uint) bool {
	var n int64
	global.DB.Model(&model.User{}).
		Where("id != ? AND role = ? AND is_active = ?", userID, "boss", true).
		Count(&n)
	return n > 0
}
