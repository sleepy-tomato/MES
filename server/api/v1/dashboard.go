package v1

import (
	"time"

	"mes-server/global"
	"mes-server/model"
	"mes-server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type DashboardAPI struct{}

// Overview 看板总览
func (a *DashboardAPI) Overview(c *gin.Context) {
	db := global.DB

	// 总订单数
	var totalOrders int64
	if err := db.Model(&model.ProductionOrder{}).Count(&totalOrders).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	// 活跃订单数（非 shipped 状态，且排除已完成的打样单）
	var activeOrders int64
	if err := db.Model(&model.ProductionOrder{}).
		Where("current_status != ?", "shipped").
		Not("order_type = ? AND current_status = ?", "sample", "customer_approved").
		Count(&activeOrders).Error; err != nil {
		utils.Error(c, 500, "查询失败")
		return
	}

	// 各状态订单统计
	type StatusCount struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	var statusCounts []StatusCount
	if err := db.Model(&model.ProductionOrder{}).
		Select("current_status as status, COUNT(*) as count").
		Where("current_status != ?", "shipped").
		Group("current_status").Scan(&statusCounts).Error; err != nil {
		global.LOG.Warn("查询状态统计失败", zap.Error(err))
		statusCounts = []StatusCount{}
	}

	// 按印刷类型统计（全部订单）
	type TypeCount struct {
		PrintType string `json:"print_type"`
		Count     int64  `json:"count"`
	}
	var typeCounts []TypeCount
	if err := db.Model(&model.ProductionOrder{}).
		Select("print_type, COUNT(*) as count").
		Group("print_type").Scan(&typeCounts).Error; err != nil {
		global.LOG.Warn("查询类型统计失败", zap.Error(err))
		typeCounts = []TypeCount{}
	}

	// 最近订单（10条）
	var recentOrders []model.ProductionOrder
	if err := db.Preload("Customer").Order("id DESC").Limit(10).Find(&recentOrders).Error; err != nil {
		global.LOG.Warn("查询最近订单失败", zap.Error(err))
		recentOrders = []model.ProductionOrder{}
	}

	// 待客户审查的订单数
	var reviewCount int64
	if err := db.Model(&model.ProductionOrder{}).
		Where("current_status = ?", "customer_review").Count(&reviewCount).Error; err != nil {
		global.LOG.Warn("查询审查订单数失败", zap.Error(err))
	}

	// 近30天每日订单数（趋势图）
	type DailyStat struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var dailyStats []DailyStat
	startDate := time.Now().AddDate(0, 0, -29).Format("2006-01-02")
	if err := db.Raw(`
		SELECT TO_CHAR(created_at, 'YYYY-MM-DD') AS date, COUNT(*) AS count
		FROM orders
		WHERE deleted_at IS NULL AND created_at >= ?
		GROUP BY TO_CHAR(created_at, 'YYYY-MM-DD')
		ORDER BY date ASC
	`, startDate).Scan(&dailyStats).Error; err != nil {
		global.LOG.Warn("查询每日订单统计失败", zap.Error(err))
		dailyStats = []DailyStat{}
	}

	// 补全缺失日期（填 0），保证趋势图是连续的 30 天
	countByDate := make(map[string]int64, len(dailyStats))
	for _, s := range dailyStats {
		countByDate[s.Date] = s.Count
	}
	filledStats := make([]DailyStat, 0, 30)
	for i := 29; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		filledStats = append(filledStats, DailyStat{Date: d, Count: countByDate[d]})
	}

	utils.Success(c, gin.H{
		"total_orders":   totalOrders,
		"active_orders":  activeOrders,
		"status_counts":  statusCounts,
		"type_counts":    typeCounts,
		"recent_orders":  recentOrders,
		"review_count":   reviewCount,
		"daily_stats":    filledStats,
	})
}
