package service

import "mes-server/model"

// ========== 数码印花 - 打样单流程 ==========
// 已创建 → 线稿已上传 → 线稿已确认 → 初样制作 → 客户审核中 → 审核已通过[终态]
// customer_approved 由审批动作触发，不在直线映射中
var sampleFlow = map[string]string{
	"created":              "line_draft_generated",
	"line_draft_generated": "line_draft_confirmed",
	"line_draft_confirmed": "initial_sample",
	"initial_sample":       "customer_review",
}

// ========== 数码印花 - 量产单流程 ==========
// 已创建 → 材料已就位 → 分化纸已就位 → 分化已完成 → 裁剪已完成 → 出货已完单[终态]
// need_cutting=false 的订单跳过裁剪：分化已完成 → 出货已完单
var massFlow = map[string]string{
	"created":                "material_ready",
	"material_ready":         "separation_paper_ready",
	"separation_paper_ready": "separation_completed",
	"separation_completed":   "cutting_completed", // need_cutting=false 时改走 shipped
	"cutting_completed":      "shipped",
}

// ========== 旧订单兼容 ==========
// 历史订单的老状态 key → 新流程汇合点，保证旧订单可以继续推进
var legacyDigitalFlow = map[string]string{
	// 打样单遗留
	"sample_confirmed":  "customer_review",
	"customer_approved": "material_ready",
	"mass_production":   "material_ready",
	"production_done":   "material_ready",
	// 旧量产单状态 → 新量产单流程
	"material_not_arrived": "material_ready",
	"material_arrived":     "separation_paper_ready",
	"paper_printing":       "separation_paper_ready",
	"paper_ready":          "separation_completed",
	"transfer_print":       "cutting_completed",
	"transfer_done":        "cutting_completed",
}

// StatusInfo 状态信息
type StatusInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// 状态中文名（旧状态 key 保留，用于历史订单展示）
var StatusNames = map[string]string{
	"created":                "已创建",
	"line_draft_generated":   "线稿已上传",
	"line_draft_confirmed":   "线稿已确认",
	"initial_sample":         "初样制作",
	"sample_confirmed":       "样品已确认",
	"customer_review":        "客户审核中",
	"customer_approved":      "审核已通过",
	"mass_production":        "量产中",
	"production_done":        "生产完成",
	"material_ready":         "材料已就位",
	"material_not_arrived":   "材料未到",
	"material_arrived":       "材料已到",
	"paper_printing":         "打纸中",
	"paper_ready":            "纸张已就位",
	"transfer_print":         "转印中",
	"transfer_done":          "转印完成",
	"separation_paper_ready": "分化纸已就位",
	"separation_completed":   "分化已完成",
	"cutting_completed":      "裁剪已完成",
	"quality_check":          "品检中",
	"quality_done":           "品检完成",
	"shipped":                "出货已完单",
}

// GetNextStatus 获取下一状态
// printType: digital（screen 丝网已下线，返回空）
// orderType: sample（打样单）/ mass（量产单），仅数码使用
// action: 正常流转时为空；客户审查时为 "approve" 或 "reject"
// needCutting: 量产单是否需要裁剪（分化完成后是否还要经过裁剪已完成）
// 返回值：nextStatus, needNewSample（是否需要创建新打样版本）
func GetNextStatus(currentStatus, printType, orderType, action string, needCutting bool) (string, bool) {
	// 客户审查特殊处理（打样线终态 customer_approved 由 approve 触发）
	if currentStatus == "customer_review" {
		if action == "approve" {
			return "customer_approved", false
		}
		if action == "reject" {
			return "initial_sample", true
		}
		return "", false
	}

	// 丝网印花已下线：历史丝网订单不再支持推进（管理员可直接删除）
	if printType == "screen" {
		return "", false
	}

	// 数码印花：起点分流
	if currentStatus == "created" {
		if orderType == "sample" {
			return "line_draft_generated", false
		}
		return "material_ready", false
	}

	// 数码印花：按订单类型查流程（未知类型按量产单处理）
	flow := massFlow
	if orderType == "sample" {
		flow = sampleFlow
	}
	if next, ok := flow[currentStatus]; ok {
		// 未选裁剪：分化完成后直接出货完单
		if currentStatus == "separation_completed" && !needCutting {
			return "shipped", false
		}
		return next, false
	}

	// 旧订单兼容
	next, ok := legacyDigitalFlow[currentStatus]
	return next, ok
}

// GetStatusFlow 获取完整状态流转列表（用于前端展示）
func GetStatusFlow(printType, orderType string, needCutting bool) []StatusInfo {
	var order []string

	if printType == "screen" {
		// 丝网印刷已下线：历史订单返回空流程，前端仅显示操作时间线
		return []StatusInfo{}
	} else if orderType == "sample" {
		// 数码打样单：6 步
		order = []string{
			"created", "line_draft_generated", "line_draft_confirmed",
			"initial_sample", "customer_review", "customer_approved",
		}
	} else {
		// 数码量产单：未选裁剪时跳过裁剪已完成
		order = []string{
			"created", "material_ready", "separation_paper_ready",
			"separation_completed",
		}
		if needCutting {
			order = append(order, "cutting_completed")
		}
		order = append(order, "shipped")
	}

	result := make([]StatusInfo, 0, len(order))
	for _, key := range order {
		if name, ok := StatusNames[key]; ok {
			result = append(result, StatusInfo{Key: key, Name: name})
		}
	}

	return result
}

// GetPreviousStatus 获取上一状态（流程退回用）
// 仅支持数码印花现行流程；created 为起点无可退；
// 丝网及旧状态的历史订单不支持退回。
// 返回值：prevStatus, ok
func GetPreviousStatus(currentStatus string, needCutting bool) (string, bool) {
	switch currentStatus {
	// 数码量产单
	case "material_ready":
		return "created", true
	case "separation_paper_ready":
		return "material_ready", true
	case "separation_completed":
		return "separation_paper_ready", true
	case "cutting_completed":
		return "separation_completed", true
	case "shipped":
		// 与正向流转对应：未选裁剪时 shipped 由 separation_completed 直达
		if needCutting {
			return "cutting_completed", true
		}
		return "separation_completed", true
	// 数码打样单
	case "line_draft_generated":
		return "created", true
	case "line_draft_confirmed":
		return "line_draft_generated", true
	case "initial_sample":
		return "line_draft_confirmed", true
	case "customer_review":
		return "initial_sample", true
	case "customer_approved":
		return "customer_review", true
	}
	return "", false
}

// IsTerminalStatus 判断是否为终态（出货已完单）
func IsTerminalStatus(status string) bool {
	return status == "shipped"
}

// IsCompletedOrder 判断订单是否已完成（不可再确认推进）
// - 出货已完单 → 完成
// - 数码打样单：审核已通过即完成
func IsCompletedOrder(o *model.ProductionOrder) bool {
	if o.CurrentStatus == "shipped" {
		return true
	}
	// 数码打样单：审核已通过即完成
	if o.OrderType == "sample" && o.CurrentStatus == "customer_approved" {
		return true
	}
	return false
}
