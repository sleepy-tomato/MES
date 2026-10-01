package v1

import (
	"strings"

	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
)

type CustomerAPI struct{}

// customerOrderStat 每客户订单统计
type customerOrderStat struct {
	CustomerID    uint  `json:"customer_id"`
	OrderCount    int64 `json:"order_count"`
	TotalQuantity int64 `json:"total_quantity"`
	ShippedCount  int64 `json:"shipped_count"`
}

// List 客户列表（附带每客户订单统计）
func (a *CustomerAPI) List(c *gin.Context) {
	var req utils.PageRequest
	c.ShouldBindQuery(&req)
	page, pageSize := utils.GetPage(req.Page, req.PageSize)

	var total int64
	var list []model.Customer

	query := global.DB.Model(&model.Customer{})
	if req.Keyword != "" {
		kw := "%" + utils.EscapeLike(req.Keyword) + "%"
		query = query.Where("name LIKE ? OR contact LIKE ? OR phone LIKE ?", kw, kw, kw)
	}
	query.Count(&total)
	query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	// 订单统计：订单数 / 数量合计 / 已完单数
	stats := make(map[uint]customerOrderStat, len(list))
	if len(list) > 0 {
		ids := make([]uint, 0, len(list))
		for _, cu := range list {
			ids = append(ids, cu.ID)
		}
		var rows []customerOrderStat
		global.DB.Model(&model.ProductionOrder{}).
			Select("customer_id, COUNT(*) AS order_count, COALESCE(SUM(quantity), 0) AS total_quantity, "+
				"COALESCE(SUM(CASE WHEN current_status = 'shipped' THEN 1 ELSE 0 END), 0) AS shipped_count").
			Where("customer_id IN ?", ids).
			Group("customer_id").
			Scan(&rows)
		for _, r := range rows {
			stats[r.CustomerID] = r
		}
	}

	result := make([]gin.H, 0, len(list))
	for _, cu := range list {
		s := stats[cu.ID]
		result = append(result, gin.H{
			"id":          cu.ID,
			"name":        cu.Name,
			"contact":     cu.Contact,
			"phone":       cu.Phone,
			"preferences": cu.Preferences,
			"notes":       cu.Notes,
			"created_at":  cu.CreatedAt,
			"order_count": s.OrderCount,
			"total_quantity": s.TotalQuantity,
			"shipped_count":  s.ShippedCount,
		})
	}

	utils.Success(c, utils.PageResponse{List: result, Total: total, Page: page, PageSize: pageSize})
}

// Get 客户详情
func (a *CustomerAPI) Get(c *gin.Context) {
	var customer model.Customer
	if err := global.DB.First(&customer, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "客户不存在")
		return
	}
	utils.Success(c, customer)
}

// Create 创建客户（白名单字段）
func (a *CustomerAPI) Create(c *gin.Context) {
	var input struct {
		Name        string `json:"name" binding:"required"`
		Contact     string `json:"contact"`
		Phone       string `json:"phone"`
		Preferences string `json:"preferences"`
		Notes       string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		utils.BadRequest(c, "客户名称不能为空白")
		return
	}
	// 重名拒绝（软删除的不算占用）
	var cnt int64
	global.DB.Model(&model.Customer{}).Where("name = ?", input.Name).Count(&cnt)
	if cnt > 0 {
		utils.BadRequest(c, "客户名称已存在")
		return
	}
	customer := model.Customer{
		Name:        input.Name,
		Contact:     input.Contact,
		Phone:       input.Phone,
		Preferences: input.Preferences,
		Notes:       input.Notes,
	}
	if err := global.DB.Create(&customer).Error; err != nil {
		utils.Error(c, 500, "创建失败: "+err.Error())
		return
	}
	utils.Created(c, customer)
}

// UpdateCustomerRequest 更新客户请求（使用指针类型区分"未传入"与"设为空"）
type UpdateCustomerRequest struct {
	Name        *string `json:"name"`
	Contact     *string `json:"contact"`
	Phone       *string `json:"phone"`
	Preferences *string `json:"preferences"`
	Notes       *string `json:"notes"`
}

// Update 更新客户
func (a *CustomerAPI) Update(c *gin.Context) {
	var customer model.Customer
	if err := global.DB.First(&customer, "id = ?", c.Param("id")).Error; err != nil {
		utils.Error(c, 404, "客户不存在")
		return
	}
	var input UpdateCustomerRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := make(map[string]interface{})
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			utils.BadRequest(c, "客户名称不能为空白")
			return
		}
		// 改名才查重（排除自己，软删除的不算占用）
		if name != customer.Name {
			var cnt int64
			global.DB.Model(&model.Customer{}).Where("name = ? AND id != ?", name, customer.ID).Count(&cnt)
			if cnt > 0 {
				utils.BadRequest(c, "客户名称已存在")
				return
			}
		}
		updates["name"] = name
	}
	if input.Contact != nil {
		updates["contact"] = *input.Contact
	}
	if input.Phone != nil {
		updates["phone"] = *input.Phone
	}
	if input.Preferences != nil {
		updates["preferences"] = *input.Preferences
	}
	if input.Notes != nil {
		updates["notes"] = *input.Notes
	}

	if len(updates) > 0 {
		if err := global.DB.Model(&customer).Updates(updates).Error; err != nil {
			utils.Error(c, 500, "更新失败")
			return
		}
	}

	global.DB.First(&customer, customer.ID)
	utils.Success(c, customer)
}

// Delete 删除客户
func (a *CustomerAPI) Delete(c *gin.Context) {
	id := c.Param("id")

	// 检查关联订单
	var count int64
	global.DB.Model(&model.ProductionOrder{}).Where("customer_id = ?", id).Count(&count)
	if count > 0 {
		utils.Error(c, 400, "该客户下存在订单，无法删除")
		return
	}

	if err := global.DB.Delete(&model.Customer{}, "id = ?", id).Error; err != nil {
		utils.Error(c, 500, "删除失败")
		return
	}
	utils.Success(c, nil)
}

// All 全量客户轻量列表（下拉筛选用，不受分页上限截断）
func (a *CustomerAPI) All(c *gin.Context) {
	var list []model.Customer
	if err := global.DB.Select("id, name").Order("name ASC").Find(&list).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}
	utils.Success(c, list)
}
