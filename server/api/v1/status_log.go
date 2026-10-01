package v1

import (
	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

// StatusLogAPI 状态日志 API
type StatusLogAPI struct{}

// ListByOrder 获取生产单的状态变更日志
func (a *StatusLogAPI) ListByOrder(c *gin.Context) {
	orderID := c.Param("id")

	var logs []model.StatusLog
	if err := global.DB.Where("order_id = ?", orderID).Order("id ASC").Find(&logs).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	utils.Success(c, logs)
}
