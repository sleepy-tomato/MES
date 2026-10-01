package v1

import (
	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// MachineAPI 机器管理 API
type MachineAPI struct{}

// ========== 请求结构体 ==========

// CreateMachineRequest 创建机器
type CreateMachineRequest struct {
	Name   string `json:"name" binding:"required"`
	Model  string `json:"model"`
	Status string `json:"status"`
	Remark string `json:"remark"`
}

// UpdateMachineRequest 更新机器
type UpdateMachineRequest struct {
	Name   *string `json:"name"`
	Model  *string `json:"model"`
	Status *string `json:"status"`
	Remark *string `json:"remark"`
}

// ========== API 方法 ==========

// List 机器列表
func (a *MachineAPI) List(c *gin.Context) {
	var machines []model.Machine
	if err := global.DB.Order("id ASC").Find(&machines).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}
	utils.Success(c, machines)
}

// Get 机器详情
func (a *MachineAPI) Get(c *gin.Context) {
	id := c.Param("id")
	var machine model.Machine
	if err := global.DB.First(&machine, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "机器不存在")
		return
	}
	utils.Success(c, machine)
}

// Create 创建机器
func (a *MachineAPI) Create(c *gin.Context) {
	var req CreateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写机器名称")
		return
	}

	machine := model.Machine{
		Name:   req.Name,
		Model:  req.Model,
		Status: req.Status,
		Remark: req.Remark,
	}
	if machine.Status == "" {
		machine.Status = "active"
	}

	if err := global.DB.Create(&machine).Error; err != nil {
		utils.Error(c, 500, "创建失败")
		return
	}
	utils.Created(c, machine)
}

// Update 更新机器
func (a *MachineAPI) Update(c *gin.Context) {
	id := c.Param("id")
	var machine model.Machine
	if err := global.DB.First(&machine, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "机器不存在")
		return
	}

	var req UpdateMachineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Model != nil {
		updates["model"] = *req.Model
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Remark != nil {
		updates["remark"] = *req.Remark
	}

	if len(updates) > 0 {
		if err := global.DB.Model(&machine).Updates(updates).Error; err != nil {
			utils.Error(c, 500, "更新失败")
			return
		}
	}

	global.DB.First(&machine, "id = ?", id)
	utils.Success(c, machine)
}

// Delete 删除机器
func (a *MachineAPI) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := global.DB.Delete(&model.Machine{}, "id = ?", id).Error; err != nil {
		utils.Error(c, 500, "删除失败")
		return
	}
	utils.Success(c, nil)
}
