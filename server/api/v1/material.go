package v1

import (
	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// MaterialAPI 材料管理 API
type MaterialAPI struct{}

// List 材料列表（全量返回，供下拉选择）
func (a *MaterialAPI) List(c *gin.Context) {
	var materials []model.Material
	if err := global.DB.Order("id ASC").Find(&materials).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}
	utils.Success(c, materials)
}

// Get 材料详情
func (a *MaterialAPI) Get(c *gin.Context) {
	id := c.Param("id")
	var material model.Material
	if err := global.DB.First(&material, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "材料不存在")
		return
	}
	utils.Success(c, material)
}

// CreateMaterialRequest 创建材料
type CreateMaterialRequest struct {
	Name   string `json:"name" binding:"required"`
	Spec   string `json:"spec"`
	Remark string `json:"remark"`
}

// Create 创建材料
func (a *MaterialAPI) Create(c *gin.Context) {
	var req CreateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写材料名称")
		return
	}

	material := model.Material{
		Name:   req.Name,
		Spec:   req.Spec,
		Remark: req.Remark,
	}
	if err := global.DB.Create(&material).Error; err != nil {
		utils.Error(c, 500, "创建失败")
		return
	}
	utils.Created(c, material)
}

// UpdateMaterialRequest 更新材料
type UpdateMaterialRequest struct {
	Name   *string `json:"name"`
	Spec   *string `json:"spec"`
	Remark *string `json:"remark"`
}

// Update 更新材料
func (a *MaterialAPI) Update(c *gin.Context) {
	id := c.Param("id")
	var material model.Material
	if err := global.DB.First(&material, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "材料不存在")
		return
	}

	var req UpdateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Spec != nil {
		updates["spec"] = *req.Spec
	}
	if req.Remark != nil {
		updates["remark"] = *req.Remark
	}

	if len(updates) > 0 {
		if err := global.DB.Model(&material).Updates(updates).Error; err != nil {
			utils.Error(c, 500, "更新失败")
			return
		}
	}

	global.DB.First(&material, "id = ?", id)
	utils.Success(c, material)
}

// Delete 删除材料
func (a *MaterialAPI) Delete(c *gin.Context) {
	id := c.Param("id")
	var material model.Material
	if err := global.DB.First(&material, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "材料不存在")
		return
	}

	// 检查是否有订单引用了该材料（按名称匹配）
	var count int64
	global.DB.Model(&model.ProductionOrder{}).
		Where("material = ?", material.Name).
		Count(&count)
	if count > 0 {
		utils.Error(c, 400, "该材料已被订单使用，无法删除")
		return
	}

	if err := global.DB.Delete(&model.Material{}, "id = ?", id).Error; err != nil {
		utils.Error(c, 500, "删除失败")
		return
	}
	utils.Success(c, nil)
}
