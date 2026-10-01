package v1

import (
	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// SampleVersionAPI 打样版本 API
type SampleVersionAPI struct{}

// ListByOrder 获取生产单的所有打样版本
func (a *SampleVersionAPI) ListByOrder(c *gin.Context) {
	orderID := c.Param("id")

	var samples []model.SampleVersion
	if err := global.DB.Where("order_id = ?", orderID).Order("version ASC").Find(&samples).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	utils.Success(c, samples)
}

// Create 手动创建打样版本
func (a *SampleVersionAPI) Create(c *gin.Context) {
	orderID := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", orderID).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	// 查询最大版本号
	var maxVersion int
	global.DB.Model(&model.SampleVersion{}).
		Where("order_id = ?", orderID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion)

	newVersion := maxVersion + 1
	sample := model.SampleVersion{
		OrderID: order.ID,
		Version: newVersion,
		Status:  "pending",
	}

	if err := global.DB.Create(&sample).Error; err != nil {
		utils.Error(c, 500, "创建失败")
		return
	}

	// 更新生产单当前版本号
	global.DB.Model(&order).Update("current_sample_version", newVersion)

	utils.Success(c, sample)
}

// Delete 删除打样版本
func (a *SampleVersionAPI) Delete(c *gin.Context) {
	sampleID := c.Param("sid")

	if err := global.DB.Delete(&model.SampleVersion{}, "id = ?", sampleID).Error; err != nil {
		utils.Error(c, 500, "删除失败")
		return
	}

	utils.Success(c, nil)
}
