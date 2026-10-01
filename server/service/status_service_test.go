package service

import (
	"testing"

	"mes-server/model"
)

// 状态机权威对照：知识库/02 业务流程与状态机.md
// 若本文件与笔记/代码不一致，属高价值发现：停下核对，不要顺手改业务代码。

func TestMassFlowLegalTransitions(t *testing.T) {
	cases := []struct {
		name        string
		from        string
		needCutting bool
		want        string
	}{
		{"已创建→材料已就位", "created", true, "material_ready"},
		{"材料已就位→分化纸已就位", "material_ready", true, "separation_paper_ready"},
		{"分化纸已就位→分化已完成", "separation_paper_ready", true, "separation_completed"},
		{"需裁剪：分化已完成→裁剪已完成", "separation_completed", true, "cutting_completed"},
		{"需裁剪：裁剪已完成→出货已完单", "cutting_completed", true, "shipped"},
		{"免裁剪：分化已完成→直达出货已完单", "separation_completed", false, "shipped"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, _ := GetNextStatus(c.from, "digital", "mass", "", c.needCutting)
			if next != c.want {
				t.Fatalf("GetNextStatus(%q, mass, needCutting=%v) = %q, 期望 %q", c.from, c.needCutting, next, c.want)
			}
		})
	}
}

func TestSampleFlowLegalTransitions(t *testing.T) {
	cases := []struct {
		name string
		from string
		want string
	}{
		{"已创建→线稿已上传", "created", "line_draft_generated"},
		{"线稿已上传→线稿已确认", "line_draft_generated", "line_draft_confirmed"},
		{"线稿已确认→初样制作", "line_draft_confirmed", "initial_sample"},
		{"初样制作→客户审核中", "initial_sample", "customer_review"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, _ := GetNextStatus(c.from, "digital", "sample", "", false)
			if next != c.want {
				t.Fatalf("GetNextStatus(%q, sample) = %q, 期望 %q", c.from, next, c.want)
			}
		})
	}
}

func TestCustomerReviewBranch(t *testing.T) {
	next, needNew := GetNextStatus("customer_review", "digital", "sample", "approve", false)
	if next != "customer_approved" || needNew {
		t.Fatalf("审核通过应到 customer_approved 且无需新版本, got (%q, %v)", next, needNew)
	}
	next, needNew = GetNextStatus("customer_review", "digital", "sample", "reject", false)
	if next != "initial_sample" || !needNew {
		t.Fatalf("驳回应回初样制作且需要新打样版本, got (%q, %v)", next, needNew)
	}
	if next, _ := GetNextStatus("customer_review", "digital", "sample", "", false); next != "" {
		t.Fatalf("客户审核中不带动作推进应被拒绝, got %q", next)
	}
}

func TestIllegalTransitionsRejected(t *testing.T) {
	cases := []struct {
		name       string
		from       string
		printType  string
		orderType  string
		needCutting bool
	}{
		{"已完单不可再推进", "shipped", "digital", "mass", true},
		{"丝网已下线：历史订单不可推进", "created", "screen", "mass", true},
		{"丝网历史状态不可推进", "mass_production", "screen", "mass", false},
		{"未知状态拒绝", "hacked_status", "digital", "mass", true},
		{"打样中不可直跳完单（只允许确定性的下一状态）", "initial_sample", "digital", "sample", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, _ := GetNextStatus(c.from, c.printType, c.orderType, "", c.needCutting)
			if c.from == "initial_sample" {
				if next != "customer_review" {
					t.Fatalf("initial_sample 的唯一合法下一状态是 customer_review, got %q", next)
				}
				return
			}
			if next != "" {
				t.Fatalf("GetNextStatus(%q, %s/%s) 应拒绝, 却得到 %q", c.from, c.printType, c.orderType, next)
			}
		})
	}
	// 注意分层：customer_approved（打样终态）在 GetNextStatus 中走 legacy 映射
	// （customer_approved→material_ready，供历史打样单汇入新量产链），
	// "已完单不可推进"的守卫在 handler 层——Confirm 在行锁事务内先做
	// IsCompletedOrder 前置检查（api/v1/production_order.go），终态订单到不了这里。
	// 完成语义由 TestTerminalAndCompleted 覆盖。
	if next, _ := GetNextStatus("customer_approved", "digital", "sample", "", false); next != "material_ready" {
		t.Fatalf("customer_approved 走 legacy 映射应到 material_ready, got %q", next)
	}
}

func TestLegacyStatusMapping(t *testing.T) {
	cases := []struct {
		name string
		from string
		want string
	}{
		{"旧:样品已确认→客户审核中", "sample_confirmed", "customer_review"},
		{"旧:审核已通过→材料已就位", "customer_approved", "material_ready"},
		{"旧:量产中→材料已就位", "mass_production", "material_ready"},
		{"旧:生产完成→材料已就位", "production_done", "material_ready"},
		{"旧:材料未到→材料已就位", "material_not_arrived", "material_ready"},
		{"旧:材料已到→分化纸已就位", "material_arrived", "separation_paper_ready"},
		{"旧:打纸中→分化纸已就位", "paper_printing", "separation_paper_ready"},
		{"旧:纸张已就位→分化已完成", "paper_ready", "separation_completed"},
		{"旧:转印中→裁剪已完成", "transfer_print", "cutting_completed"},
		{"旧:转印完成→裁剪已完成", "transfer_done", "cutting_completed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			next, ok := GetNextStatus(c.from, "digital", "mass", "", true)
			if !ok || next != c.want {
				t.Fatalf("旧状态 %q 汇入新流程应到 %q (ok=%v), got %q", c.from, c.want, ok, next)
			}
		})
	}
}

func TestRollbackPreviousStatus(t *testing.T) {
	cases := []struct {
		name        string
		from        string
		needCutting bool
		want        string
	}{
		{"材料已就位→已创建", "material_ready", true, "created"},
		{"分化纸已就位→材料已就位", "separation_paper_ready", true, "material_ready"},
		{"分化已完成→分化纸已就位", "separation_completed", true, "separation_paper_ready"},
		{"需裁剪:裁剪已完成→分化已完成", "cutting_completed", true, "separation_completed"},
		{"需裁剪:已完单→裁剪已完成", "shipped", true, "cutting_completed"},
		{"免裁剪:已完单→分化已完成", "shipped", false, "separation_completed"},
		{"打样:线稿已上传→已创建", "line_draft_generated", false, "created"},
		{"打样:线稿已确认→线稿已上传", "line_draft_confirmed", false, "line_draft_generated"},
		{"打样:初样制作→线稿已确认", "initial_sample", false, "line_draft_confirmed"},
		{"打样:客户审核中→初样制作", "customer_review", false, "initial_sample"},
		{"打样:审核已通过→客户审核中", "customer_approved", false, "customer_review"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prev, ok := GetPreviousStatus(c.from, c.needCutting)
			if !ok || prev != c.want {
				t.Fatalf("GetPreviousStatus(%q, needCutting=%v) = (%q, %v), 期望 %q", c.from, c.needCutting, prev, ok, c.want)
			}
		})
	}
	if prev, ok := GetPreviousStatus("created", true); ok || prev != "" {
		t.Fatalf("起点 created 不可退回, got (%q, %v)", prev, ok)
	}
}

func TestGetStatusFlow(t *testing.T) {
	cases := []struct {
		name        string
		printType   string
		orderType   string
		needCutting bool
		wantLen     int
		wantLast    string
	}{
		{"量产+需裁剪=6节点", "digital", "mass", true, 6, "shipped"},
		{"量产+免裁剪=5节点(无裁剪)", "digital", "mass", false, 5, "shipped"},
		{"打样=6节点", "digital", "sample", false, 6, "customer_approved"},
		{"丝网已下线=空流程", "screen", "mass", true, 0, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			flow := GetStatusFlow(c.printType, c.orderType, c.needCutting)
			if len(flow) != c.wantLen {
				t.Fatalf("流程节点数 = %d, 期望 %d (%v)", len(flow), c.wantLen, flow)
			}
			if c.wantLen > 0 && flow[len(flow)-1].Key != c.wantLast {
				t.Fatalf("末节点 = %q, 期望 %q", flow[len(flow)-1].Key, c.wantLast)
			}
		})
	}
	// 免裁剪流程不应包含裁剪节点
	for _, s := range GetStatusFlow("digital", "mass", false) {
		if s.Key == "cutting_completed" {
			t.Fatal("免裁剪流程不应出现 cutting_completed 节点")
		}
	}
}

func TestTerminalAndCompleted(t *testing.T) {
	if !IsTerminalStatus("shipped") {
		t.Fatal("shipped 应为终态")
	}
	if IsTerminalStatus("separation_completed") {
		t.Fatal("非 shipped 不应判为终态")
	}
	cases := []struct {
		name string
		o    model.ProductionOrder
		want bool
	}{
		{"量产已完单=完成", model.ProductionOrder{CurrentStatus: "shipped", OrderType: "mass"}, true},
		{"打样审核通过=完成", model.ProductionOrder{CurrentStatus: "customer_approved", OrderType: "sample"}, true},
		{"量产生产完成(旧状态)=未完成", model.ProductionOrder{CurrentStatus: "production_done", OrderType: "mass"}, false},
		{"打样客户审核中=未完成", model.ProductionOrder{CurrentStatus: "customer_review", OrderType: "sample"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsCompletedOrder(&c.o); got != c.want {
				t.Fatalf("IsCompletedOrder(%+v) = %v, 期望 %v", c.o, got, c.want)
			}
		})
	}
}
