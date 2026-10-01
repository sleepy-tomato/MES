package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mes-server/global"
	"mes-server/model"
	"mes-server/service"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ProductionOrderAPI 生产单 API
type ProductionOrderAPI struct{}

// 允许上传的图片格式（打样图）
var allowedImageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true,
	".gif": true, ".webp": true, ".bmp": true,
}

// 允许上传的文件格式（线稿：图片 + PS/CDR/AI/PDF 设计源文件）
var allowedUploadExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true,
	".gif": true, ".webp": true, ".bmp": true,
	".psd": true, ".cdr": true, ".ai": true, ".pdf": true,
}

// validateImageFile 验证上传文件是否为允许的图片格式
func validateImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return allowedImageExts[ext]
}

// validateUploadFile 验证上传文件是否为允许的格式（图片 + 设计源文件）
func validateUploadFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return allowedUploadExts[ext]
}

// ========== 请求/响应结构体 ==========

// CreateOrderRequest 创建生产单
type CreateOrderRequest struct {
	OrderNo          string   `json:"order_no"`
	CustomerID       uint     `json:"customer_id" binding:"required"`
	ProductName      string   `json:"product_name" binding:"required"`
	ProductCode      string   `json:"product_code"`
	PrintType        string   `json:"print_type" binding:"required"` // digital（丝网已下线）
	OrderType        string   `json:"order_type"`                    // sample=打样单 / mass=量产单
	ProductionMethod string   `json:"production_method"`             // piece=片印 / batch=批印
	MachineID        uint     `json:"machine_id"`                    // 生产机器
	ArchivePath      string   `json:"archive_path"`                  // 档案路径
	Pressurized      bool     `json:"pressurized"`                   // 加压
	Temperature      string   `json:"temperature"`                   // 温度
	Speed            string   `json:"speed"`                         // 转速
	IsRush           bool     `json:"is_rush"`                       // 加急
	NeedCutting      *bool    `json:"need_cutting"`                  // 是否需要裁剪（默认是；否则分化完成后直接出货完单）
	ArtworkURLs      []string `json:"artwork_urls"`                  // 图稿
	Quantity         int      `json:"quantity"`
	Material         string   `json:"material"`     // 产品材料
	Unit             string   `json:"unit"`         // 单位
	UnitPrice        float64  `json:"unit_price"`   // 单价
	PrintLength      float64  `json:"print_length"` // 打纸数（米），数码印刷用
}

// UpdateOrderRequest 更新生产单
type UpdateOrderRequest struct {
	CustomerID       *uint     `json:"customer_id"`
	OrderNo          *string   `json:"order_no"`
	ProductName      *string   `json:"product_name"`
	ProductCode      *string   `json:"product_code"`
	Quantity         *int      `json:"quantity"`
	Material         *string   `json:"material"`
	Unit             *string   `json:"unit"`
	UnitPrice        *float64  `json:"unit_price"`
	PrintLength      *float64  `json:"print_length"`
	LineDraftFile    *string   `json:"line_draft_file"`
	MaterialReady    *bool     `json:"material_ready"`
	OrderType        *string   `json:"order_type"` // 仅接收，不写入（创建后不可切换订单类型）
	ProductionMethod *string   `json:"production_method"`
	MachineID        *uint     `json:"machine_id"`
	ArchivePath      *string   `json:"archive_path"`
	Pressurized      *bool     `json:"pressurized"`
	Temperature      *string   `json:"temperature"`
	Speed            *string   `json:"speed"`
	IsRush           *bool     `json:"is_rush"`
	NeedCutting      *bool     `json:"need_cutting"`
	ArtworkURLs      *[]string `json:"artwork_urls"`
}

// ConfirmRequest 确认请求
type ConfirmRequest struct {
	Action       string `json:"action"`        // 客户审查时: "approve" 或 "reject"
	Remark       string `json:"remark"`        // 可选备注
	Machine      string `json:"machine"`       // 审核通过：机器
	Temperature  string `json:"temperature"`   // 审核通过：温度
	Speed        string `json:"speed"`         // 审核通过：转速
	Pressure     *bool  `json:"pressure"`      // 审核通过：是否加压
	ConfirmImage string `json:"confirm_image"` // 审核通过：客户确认样品图路径
}

// OrderListQuery 列表查询参数
type OrderListQuery struct {
	Page        int    `form:"page"`
	PageSize    int    `form:"page_size"`
	Keyword     string `form:"keyword"`
	CustomerID  *uint  `form:"customer_id"`
	Status      string `form:"status"`
	PrintType   string `form:"print_type"`
	NeedCutting *bool  `form:"need_cutting"` // 状态筛选区分裁剪/免裁剪分支时组合使用
}

// ========== API 方法 ==========

// List 生产单列表
func (a *ProductionOrderAPI) List(c *gin.Context) {
	var query OrderListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	page, pageSize := utils.GetPage(query.Page, query.PageSize)

	db := global.DB.Model(&model.ProductionOrder{}).Preload("Customer")
	if query.Keyword != "" {
		kw := "%" + utils.EscapeLike(query.Keyword) + "%"
		db = db.Where("order_no LIKE ? OR product_name LIKE ? OR product_code LIKE ?", kw, kw, kw)
	}
	if query.CustomerID != nil && *query.CustomerID > 0 {
		db = db.Where("customer_id = ?", *query.CustomerID)
	}
	if query.NeedCutting != nil {
		db = db.Where("need_cutting = ?", *query.NeedCutting)
	}
	if query.Status != "" {
		db = db.Where("current_status = ?", query.Status)
	}
	if query.PrintType != "" {
		db = db.Where("print_type = ?", query.PrintType)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	// 加急订单全局置顶（跨分页），其余按创建倒序
	var orders []model.ProductionOrder
	if err := db.Order("is_rush DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	if isWorkerRole(c) {
		for i := range orders {
			orders[i].UnitPrice = 0
		}
	}

	utils.Success(c, utils.PageResponse{
		List:     orders,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// Get 生产单详情
func (a *ProductionOrderAPI) Get(c *gin.Context) {
	id := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.Preload("Customer").Preload("Machine").First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	// 获取状态日志
	var statusLogs []model.StatusLog
	global.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&statusLogs)

	// 获取打样版本
	var samples []model.SampleVersion
	global.DB.Where("order_id = ?", order.ID).Order("version ASC").Find(&samples)

	// 获取完整状态流程
	statusFlow := service.GetStatusFlow(order.PrintType, order.OrderType, order.NeedCutting)

	if isWorkerRole(c) {
		order.UnitPrice = 0
	}

	utils.Success(c, gin.H{
		"order":       order,
		"status_logs": statusLogs,
		"samples":     samples,
		"status_flow": statusFlow,
	})
}

// Create 创建生产单
func (a *ProductionOrderAPI) Create(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请填写必填字段")
		return
	}

	// 验证印刷类型（丝网印刷已下线，仅支持数码）
	if req.PrintType != "digital" {
		utils.BadRequest(c, "印刷类型仅支持数码印花")
		return
	}

	// 验证订单类型：必须选打样单/量产单
	if req.OrderType != "sample" && req.OrderType != "mass" {
		utils.BadRequest(c, "必须指定订单类型（打样单/量产单）")
		return
	}

	// 验证客户存在（与编辑订单口径一致，避免外键 500）
	var customerCnt int64
	global.DB.Model(&model.Customer{}).Where("id = ?", req.CustomerID).Count(&customerCnt)
	if customerCnt == 0 {
		utils.BadRequest(c, "客户不存在")
		return
	}

	// 验证生产方式（可选：piece/batch）
	if req.ProductionMethod != "" && req.ProductionMethod != "piece" && req.ProductionMethod != "batch" {
		utils.BadRequest(c, "生产方式必须为 piece（片印）或 batch（批印）")
		return
	}

	// 生成订单号
	if req.OrderNo == "" {
		req.OrderNo = generateOrderNo()
	}

	// 检查订单号唯一性（含软删除记录，防止唯一索引冲突）
	var existCount int64
	global.DB.Unscoped().Model(&model.ProductionOrder{}).Where("order_no = ?", req.OrderNo).Count(&existCount)
	if existCount > 0 {
		utils.BadRequest(c, "订单号已存在")
		return
	}

	// 获取当前用户ID
	userID := getUserID(c)

	order := model.ProductionOrder{
		OrderNo:          req.OrderNo,
		CustomerID:       req.CustomerID,
		ProductName:      req.ProductName,
		ProductCode:      req.ProductCode,
		Quantity:         req.Quantity,
		Material:         req.Material,
		Unit:             req.Unit,
		UnitPrice:        req.UnitPrice,
		PrintType:        req.PrintType,
		OrderType:        req.OrderType,
		ProductionMethod: req.ProductionMethod,
		MachineID:        req.MachineID,
		ArchivePath:      req.ArchivePath,
		Pressurized:      req.Pressurized,
		Temperature:      req.Temperature,
		Speed:            req.Speed,
		IsRush:           req.IsRush,
		NeedCutting:      req.NeedCutting == nil || *req.NeedCutting,
		ArtworkURLs:      marshalStringSlice(req.ArtworkURLs),
		PrintLength:      req.PrintLength,
		CreatedBy:        &userID,
	}

	if err := global.DB.Create(&order).Error; err != nil {
		global.LOG.Error("创建生产单失败", zap.Error(err))
		utils.Error(c, 500, "创建失败，请重试")
		return
	}

	// 记录初始状态日志
	global.DB.Create(&model.StatusLog{
		OrderID:      order.ID,
		ToStatus:     "created",
		OperatedBy:   userID,
		OperatorName: getUsername(c),
	})

	global.DB.Preload("Customer").First(&order, order.ID)

	// 订单已创建：按通知规则异步推送（未配置则不推）
	go service.NotifyStatusChanged(order.ID, "created", getOperatorName(c))

	utils.Created(c, order)
}

// Update 更新生产单
func (a *ProductionOrderAPI) Update(c *gin.Context) {
	id := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	var req UpdateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := make(map[string]interface{})

	if req.CustomerID != nil {
		// 客户必须真实存在（软删的不算），避免挂上悬空外键
		var cnt int64
		global.DB.Model(&model.Customer{}).Where("id = ?", *req.CustomerID).Count(&cnt)
		if cnt == 0 {
			utils.BadRequest(c, "客户不存在")
			return
		}
		if *req.CustomerID != order.CustomerID {
			updates["customer_id"] = *req.CustomerID
		}
	}
	if req.OrderNo != nil {
		if *req.OrderNo != order.OrderNo {
			// 含软删除记录一起查，避免撞唯一索引后报 500
			var count int64
			global.DB.Unscoped().Model(&model.ProductionOrder{}).Where("order_no = ? AND id != ?", *req.OrderNo, order.ID).Count(&count)
			if count > 0 {
				utils.BadRequest(c, "订单号已存在")
				return
			}
			updates["order_no"] = *req.OrderNo
		}
	}
	if req.ProductName != nil {
		updates["product_name"] = *req.ProductName
	}
	if req.ProductCode != nil {
		updates["product_code"] = *req.ProductCode
	}
	if req.Quantity != nil {
		updates["quantity"] = *req.Quantity
	}
	if req.Material != nil {
		updates["material"] = *req.Material
	}
	if req.Unit != nil {
		updates["unit"] = *req.Unit
	}
	if req.UnitPrice != nil {
		updates["unit_price"] = *req.UnitPrice
	}
	if req.PrintLength != nil {
		updates["print_length"] = *req.PrintLength
	}
	if req.LineDraftFile != nil {
		updates["line_draft_file"] = *req.LineDraftFile
	}
	if req.MaterialReady != nil {
		updates["material_ready"] = *req.MaterialReady
	}
	if req.ProductionMethod != nil {
		updates["production_method"] = *req.ProductionMethod
	}
	if req.MachineID != nil {
		updates["machine_id"] = *req.MachineID
	}
	if req.ArchivePath != nil {
		updates["archive_path"] = *req.ArchivePath
	}
	if req.Pressurized != nil {
		updates["pressurized"] = *req.Pressurized
	}
	if req.Temperature != nil {
		updates["temperature"] = *req.Temperature
	}
	if req.Speed != nil {
		updates["speed"] = *req.Speed
	}
	if req.IsRush != nil {
		updates["is_rush"] = *req.IsRush
	}
	if req.NeedCutting != nil {
		updates["need_cutting"] = *req.NeedCutting
	}
	if req.ArtworkURLs != nil {
		updates["artwork_urls"] = marshalStringSlice(*req.ArtworkURLs)
	}

	if len(updates) > 0 {
		if err := global.DB.Model(&order).Updates(updates).Error; err != nil {
			utils.Error(c, 500, "更新失败")
			return
		}
	}

	global.DB.Preload("Customer").First(&order, order.ID)
	utils.Success(c, order)
}

// Delete 删除生产单
func (a *ProductionOrderAPI) Delete(c *gin.Context) {
	id := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	// 已出货订单也可删除：路由层 RequireRole("boss") 已限定仅管理员可删，
	// 含结算依据的完单订单由管理员自行判断后删除

	// 收集订单占用的磁盘文件，事务成功后清理
	files := collectUploadFiles(order.LineDraftFile)
	files = append(files, collectUploadFiles(unmarshalStringSlice(order.ArtworkURLs)...)...)
	var samples []model.SampleVersion
	global.DB.Where("order_id = ?", order.ID).Find(&samples)
	for i := range samples {
		files = append(files, collectUploadFiles(samples[i].Images...)...)
	}

	err := global.DB.Transaction(func(tx *gorm.DB) error {
		// 删除状态日志
		if err := tx.Where("order_id = ?", id).Delete(&model.StatusLog{}).Error; err != nil {
			return err
		}
		// 删除打样版本
		if err := tx.Where("order_id = ?", id).Delete(&model.SampleVersion{}).Error; err != nil {
			return err
		}
		// 删除生产单
		if err := tx.Delete(&model.ProductionOrder{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		utils.Error(c, 500, "删除失败")
		return
	}

	removeUploadFiles(files)
	utils.Success(c, nil)
}

// Confirm 确认当前节点，推进到下一状态
func (a *ProductionOrderAPI) Confirm(c *gin.Context) {
	id := c.Param("id")

	var req ConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空 body
		req = ConfirmRequest{}
	}

	// 状态机校验失败哨兵错误（事务内基于行锁后的最新数据判定）
	var (
		errOrderCompleted = errors.New("该生产单已完成，无法继续确认")
		errNeedAction     = errors.New("客户审查需要指定 action 为 approve 或 reject")
		errNoNextStatus   = errors.New("无法确定下一状态")
		errStatusChanged  = errors.New("订单状态已被其他操作更新")
	)

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}
	// 记录请求发起时看到的状态，事务内行锁重读后必须一致才允许推进（防双击连跳两级）
	seenStatus := order.CurrentStatus

	userID := getUserID(c)
	userName := getUsername(c)

	var nextStatus string
	var needNewSample bool

	err := global.DB.Transaction(func(tx *gorm.DB) error {
		// 行锁重读：并发请求在此排队，读到的一定是最新已提交状态
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id = ?", order.ID).Error; err != nil {
			return err
		}
		// 状态已被并发请求推进：本次请求视为过期，拒绝而不是基于新状态再推一步
		if order.CurrentStatus != seenStatus {
			return errStatusChanged
		}

		// 检查是否已完成
		if service.IsCompletedOrder(&order) {
			return errOrderCompleted
		}

		// 客户审查需要 action
		if order.CurrentStatus == "customer_review" && req.Action != "approve" && req.Action != "reject" {
			return errNeedAction
		}

		// 获取下一状态
		nextStatus, needNewSample = service.GetNextStatus(order.CurrentStatus, order.PrintType, order.OrderType, req.Action, order.NeedCutting)
		if nextStatus == "" {
			return errNoNextStatus
		}

		// 如果是驳回，创建新打样版本
		if needNewSample {
			newVersion := order.CurrentSampleVersion + 1
			sample := model.SampleVersion{
				OrderID: order.ID,
				Version: newVersion,
				Status:  "pending",
			}
			if err := tx.Create(&sample).Error; err != nil {
				return err
			}
			// 更新订单当前打样版本号
			if err := tx.Model(&order).Update("current_sample_version", newVersion).Error; err != nil {
				return err
			}
		}

		// 如果是客户通过，把当前打样版本标记为 approved，并写入机器/温度/转速/加压 + 确认样品图
		if order.CurrentStatus == "customer_review" && req.Action == "approve" {
			var sample model.SampleVersion
			if err := tx.Where("order_id = ? AND version = ?", order.ID, order.CurrentSampleVersion).First(&sample).Error; err == nil {
				updates := map[string]interface{}{
					"status":       "approved",
					"confirmed_by": userID,
					"confirmed_at": time.Now(),
				}
				if req.Machine != "" {
					updates["machine"] = req.Machine
				}
				if req.Temperature != "" {
					updates["temperature"] = req.Temperature
				}
				if req.Speed != "" {
					updates["speed"] = req.Speed
				}
				if req.Pressure != nil {
					updates["pressure"] = *req.Pressure
				}
				// 确认样品图：追加到版本图片数组
				if req.ConfirmImage != "" {
					images := sample.Images
					images = append(images, req.ConfirmImage)
					jsonImages, _ := json.Marshal(images)
					updates["images"] = string(jsonImages)
				}
				if err := tx.Model(&sample).Updates(updates).Error; err != nil {
					return err
				}
			}
		}

		// 初始打样完成时，创建第一个打样版本（机器/温度/转速/加压在审核通过时填写）
		if order.CurrentStatus == "initial_sample" && order.CurrentSampleVersion == 0 {
			newVersion := 1
			sample := model.SampleVersion{
				OrderID: order.ID,
				Version: newVersion,
				Status:  "pending",
			}
			if err := tx.Create(&sample).Error; err != nil {
				return err
			}
			if err := tx.Model(&order).Update("current_sample_version", newVersion).Error; err != nil {
				return err
			}
		}

		// 记录状态日志
		log := model.StatusLog{
			OrderID:      order.ID,
			FromStatus:   order.CurrentStatus,
			ToStatus:     nextStatus,
			OperatedBy:   userID,
			OperatorName: userName,
			Remark:       req.Remark,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}

		// 更新状态
		if err := tx.Model(&order).Update("current_status", nextStatus).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, errOrderCompleted):
			utils.BadRequest(c, errOrderCompleted.Error())
		case errors.Is(err, errNeedAction):
			utils.BadRequest(c, errNeedAction.Error())
		case errors.Is(err, errNoNextStatus):
			utils.BadRequest(c, errNoNextStatus.Error())
		case errors.Is(err, errStatusChanged):
			utils.Error(c, 409, "订单状态已更新，请刷新页面后重试")
		default:
			global.LOG.Error("确认推进失败", zap.Uint("order_id", order.ID), zap.Error(err))
			utils.Error(c, 500, "确认失败，请重试")
		}
		return
	}

	// 状态推进到新环节：按通知规则异步推送企业微信（发送失败不影响确认结果）
	go service.NotifyStatusChanged(order.ID, nextStatus, getOperatorName(c))

	// 重新查询完整数据
	global.DB.Preload("Customer").First(&order, order.ID)
	var statusLogs []model.StatusLog
	global.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&statusLogs)
	var samples []model.SampleVersion
	global.DB.Where("order_id = ?", order.ID).Order("version ASC").Find(&samples)

	utils.Success(c, gin.H{
		"order":       order,
		"status_logs": statusLogs,
		"samples":     samples,
	})
}

// Rollback 流程退回上一步（纠错用）：把订单回退到当前流程的上一个节点
func (a *ProductionOrderAPI) Rollback(c *gin.Context) {
	id := c.Param("id")

	// 丝网及旧状态的历史订单、起点 created 均不可退
	errCannotRollback := errors.New("当前状态无法退回")

	var order model.ProductionOrder
	var prevStatus string
	err := global.DB.Transaction(func(tx *gorm.DB) error {
		// 行锁重读，避免并发推进/退回交错
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id = ?", id).Error; err != nil {
			return err
		}
		prev, ok := service.GetPreviousStatus(order.CurrentStatus, order.NeedCutting)
		if !ok {
			return errCannotRollback
		}
		prevStatus = prev
		log := model.StatusLog{
			OrderID:      order.ID,
			FromStatus:   order.CurrentStatus,
			ToStatus:     prev,
			OperatedBy:   getUserID(c),
			OperatorName: getUsername(c),
			Remark:       "退回上一步",
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		return tx.Model(&order).Update("current_status", prev).Error
	})

	if err != nil {
		if errors.Is(err, errCannotRollback) {
			utils.BadRequest(c, errCannotRollback.Error())
			return
		}
		global.LOG.Error("流程退回失败", zap.Error(err))
		utils.Error(c, 500, "退回失败，请重试")
		return
	}

	// 退回到某环节：异步通知该环节配置的人重新处理（发送失败不影响退回结果）
	go service.NotifyStatusRolledBack(order.ID, prevStatus, getOperatorName(c))

	global.DB.Preload("Customer").Preload("Machine").First(&order, "id = ?", id)
	utils.Success(c, order)
}

// UploadLineDraft 上传线稿文件
func (a *ProductionOrderAPI) UploadLineDraft(c *gin.Context) {
	id := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", id).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "请选择文件")
		return
	}

	// 验证文件格式（图片 + PS/CDR/AI/PDF 设计源文件）
	if !validateUploadFile(file.Filename) {
		utils.BadRequest(c, "不支持的文件格式，仅允许 jpg/png/gif/webp/bmp/psd/cdr/ai/pdf")
		return
	}

	// 验证文件大小
	maxSize := int64(global.CONFIG.Upload.MaxSize)
	if maxSize <= 0 {
		maxSize = 50 // 默认 50MB
	}
	if file.Size > maxSize*1024*1024 {
		utils.BadRequest(c, fmt.Sprintf("文件过大，最大允许 %dMB", maxSize))
		return
	}

	// 保存文件（ensureUploadDir 会强制 755，避免容器 umask 差异导致 nginx 403）
	uploadDir := filepath.Join(global.CONFIG.Upload.Path, "line_drafts", time.Now().Format("2006-01"))
	if err := ensureUploadDir(uploadDir); err != nil {
		utils.Error(c, 500, "创建目录失败")
		return
	}

	ext := filepath.Ext(file.Filename)
	saveName := uuid.New().String()[:8] + ext
	savePath := filepath.Join(uploadDir, saveName)
	if err := c.SaveUploadedFile(file, savePath, 0755); err != nil {
		utils.Error(c, 500, "文件保存失败")
		return
	}
	os.Chmod(savePath, 0644) // 确保 nginx 用户可读

	// 更新订单 — 直接构造 URL 路径，避免 TrimPrefix 的相对路径 bug
	relativePath := "/uploads/line_drafts/" + time.Now().Format("2006-01") + "/" + saveName
	global.DB.Model(&order).Update("line_draft_file", relativePath)

	utils.Success(c, gin.H{"file_path": relativePath})
}

// UploadSampleImage 上传打样图片
func (a *ProductionOrderAPI) UploadSampleImage(c *gin.Context) {
	orderID := c.Param("id")

	var order model.ProductionOrder
	if err := global.DB.First(&order, "id = ?", orderID).Error; err != nil {
		utils.Error(c, 404, "生产单不存在")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "请选择文件")
		return
	}
	// 验证文件格式
	if !validateImageFile(file.Filename) {
		utils.BadRequest(c, "不支持的文件格式，仅允许 jpg/png/gif/webp/bmp")
		return
	}

	// 验证文件大小
	maxSize2 := int64(global.CONFIG.Upload.MaxSize)
	if maxSize2 <= 0 {
		maxSize2 = 50
	}
	if file.Size > maxSize2*1024*1024 {
		utils.BadRequest(c, fmt.Sprintf("文件过大，最大允许 %dMB", maxSize2))
		return
	}

	// 保存文件
	uploadDir := filepath.Join(global.CONFIG.Upload.Path, "samples", time.Now().Format("2006-01"))
	if err := ensureUploadDir(uploadDir); err != nil {
		utils.Error(c, 500, "创建目录失败")
		return
	}

	ext := filepath.Ext(file.Filename)
	saveName := uuid.New().String()[:8] + ext
	savePath := filepath.Join(uploadDir, saveName)
	if err := c.SaveUploadedFile(file, savePath, 0755); err != nil {
		utils.Error(c, 500, "文件保存失败")
		return
	}
	os.Chmod(savePath, 0644)

	relativePath := "/uploads/samples/" + time.Now().Format("2006-01") + "/" + saveName

	// 获取或创建当前打样版本
	var sample model.SampleVersion
	err = global.DB.Where("order_id = ? AND version = ?", order.ID, order.CurrentSampleVersion).First(&sample).Error
	if err != nil {
		// 创建新版本
		newVersion := order.CurrentSampleVersion
		if newVersion == 0 {
			newVersion = 1
		}
		sample = model.SampleVersion{
			OrderID: order.ID,
			Version: newVersion,
			Status:  "pending",
			Images:  []string{},
		}
		if err := global.DB.Create(&sample).Error; err != nil {
			utils.Error(c, 500, "创建打样版本失败")
			return
		}
		if newVersion > order.CurrentSampleVersion {
			global.DB.Model(&order).Update("current_sample_version", newVersion)
		}
	}

	// 追加图片到 Images 数组
	sample.Images = append(sample.Images, relativePath)
	jsonImages, _ := json.Marshal(sample.Images)
	if err := global.DB.Model(&sample).Update("images", string(jsonImages)).Error; err != nil {
		utils.Error(c, 500, "保存图片失败")
		return
	}

	utils.Success(c, gin.H{"file_path": relativePath, "sample_id": sample.ID})
}

// MyConfirmations 我的待确认列表
// UploadArtwork 上传图稿（订单创建前先上传文件，返回 URL）
func (a *ProductionOrderAPI) UploadArtwork(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "请选择文件")
		return
	}

	if !validateImageFile(file.Filename) {
		utils.BadRequest(c, "图稿仅支持图片格式 jpg/png/gif/webp/bmp")
		return
	}

	maxSize := int64(global.CONFIG.Upload.MaxSize)
	if maxSize <= 0 {
		maxSize = 50
	}
	if file.Size > maxSize*1024*1024 {
		utils.BadRequest(c, fmt.Sprintf("文件过大，最大允许 %dMB", maxSize))
		return
	}

	uploadDir := filepath.Join(global.CONFIG.Upload.Path, "artworks", time.Now().Format("2006-01"))
	if err := ensureUploadDir(uploadDir); err != nil {
		utils.Error(c, 500, "创建目录失败")
		return
	}

	ext := filepath.Ext(file.Filename)
	saveName := uuid.New().String()[:8] + ext
	savePath := filepath.Join(uploadDir, saveName)
	if err := c.SaveUploadedFile(file, savePath, 0755); err != nil {
		utils.Error(c, 500, "文件保存失败")
		return
	}
	os.Chmod(savePath, 0644)

	relativePath := "/uploads/artworks/" + time.Now().Format("2006-01") + "/" + saveName

	utils.Success(c, gin.H{"file_path": relativePath})
}

func (a *ProductionOrderAPI) MyConfirmations(c *gin.Context) {
	var query OrderListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		// 忽略绑定错误
	}
	page, pageSize := utils.GetPage(query.Page, query.PageSize)

	db := global.DB.Model(&model.ProductionOrder{}).
		Preload("Customer").
		Where("current_status != ?", "shipped").
		Not("order_type = ? AND current_status = ?", "sample", "customer_approved")

	if query.Keyword != "" {
		kw := "%" + utils.EscapeLike(query.Keyword) + "%"
		db = db.Where("order_no LIKE ? OR product_name LIKE ? OR product_code LIKE ?", kw, kw, kw)
	}
	if query.CustomerID != nil && *query.CustomerID > 0 {
		db = db.Where("customer_id = ?", *query.CustomerID)
	}
	if query.NeedCutting != nil {
		db = db.Where("need_cutting = ?", *query.NeedCutting)
	}
	if query.PrintType != "" {
		db = db.Where("print_type = ?", query.PrintType)
	}
	if query.Status != "" {
		db = db.Where("current_status = ?", query.Status)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	var orders []model.ProductionOrder
	if err := db.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	if isWorkerRole(c) {
		for i := range orders {
			orders[i].UnitPrice = 0
		}
	}

	utils.Success(c, utils.PageResponse{
		List:     orders,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// ========== 辅助函数 ==========

// ensureUploadDir 创建上传目录并强制 0755。
// 容器环境 umask 可能是 0027，单靠 MkdirAll(0755) 会得到 750 目录，
// 导致 nginx（nginx 用户无权进入）返回 403，因此创建后显式 Chmod 兜底。
func ensureUploadDir(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.Chmod(dir, 0755)
}

// generateOrderNo 生成订单号 YYYYMMDD-XXX
// 使用 order_seqs 表做原子自增，避免并发冲突
func generateOrderNo() string {
	datePrefix := time.Now().Format("20060102")
	var seq int
	if err := global.DB.Raw(`
		INSERT INTO order_seqs (date, seq) VALUES (?, 1)
		ON CONFLICT (date) DO UPDATE SET seq = order_seqs.seq + 1
		RETURNING seq
	`, datePrefix).Scan(&seq).Error; err != nil {
		// 数据库异常时回退到时间戳方案，保证服务不中断
		return fmt.Sprintf("%s-%s", datePrefix, time.Now().Format("150405"))
	}
	return fmt.Sprintf("%s-%03d", datePrefix, seq)
}

// collectUploadFiles 把 /uploads/xxx 的 URL 转成磁盘路径并做越界防御
func collectUploadFiles(urls ...string) []string {
	root := global.CONFIG.Upload.Path
	if root == "" {
		return nil
	}
	cleanRoot := filepath.Clean(root)
	var out []string
	for _, u := range urls {
		if u == "" {
			continue
		}
		rel := strings.TrimPrefix(u, "/uploads")
		p := filepath.Clean(filepath.Join(root, rel))
		if p == cleanRoot || !strings.HasPrefix(p, cleanRoot+string(os.PathSeparator)) {
			continue // 路径越出上传根目录，防御性跳过
		}
		out = append(out, p)
	}
	return out
}

// removeUploadFiles 尽力清理磁盘文件，失败仅记日志（不影响主流程）
func removeUploadFiles(paths []string) {
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			global.LOG.Warn("删除上传文件失败", zap.String("path", p), zap.Error(err))
		}
	}
}

// getUserID 从上下文获取用户ID
func getUserID(c *gin.Context) uint {
	id, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	return id.(uint)
}

// getUsername 从上下文获取用户名
func getUsername(c *gin.Context) string {
	name, exists := c.Get("username")
	if !exists {
		return ""
	}
	return name.(string)
}

// getOperatorName 通知卡片用的操作人显示名：优先真实姓名，缺失时退回登录名
func getOperatorName(c *gin.Context) string {
	if v, exists := c.Get("real_name"); exists {
		if name, _ := v.(string); name != "" {
			return name
		}
	}
	return getUsername(c)
}

// isWorkerRole 判断当前请求者是否工人（工人不下发单价）
func isWorkerRole(c *gin.Context) bool {
	role, _ := c.Get("role")
	return role == "worker"
}

// marshalStringSlice 字符串数组转 JSON（图稿存储用），空数组存空串
func marshalStringSlice(list []string) string {
	if len(list) == 0 {
		return ""
	}
	data, err := json.Marshal(list)
	if err != nil {
		return ""
	}
	return string(data)
}

// unmarshalStringSlice JSON 转字符串数组（图稿读取用），空串/非法 JSON 返回 nil
func unmarshalStringSlice(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}
