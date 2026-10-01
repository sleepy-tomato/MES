package router

import (
	v1 "mes-server/api/v1"
	"mes-server/middleware"

	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由
func InitRouter(r *gin.Engine) {
	api := r.Group("/api")

	// ========================
	// 公开路由（无需登录）
	// ========================
	authAPI := &v1.AuthAPI{}
	auth := api.Group("/auth")
	{
		auth.POST("/login", authAPI.Login)
	}

	// 企业微信回调（公开：后台"接收消息服务器URL"验证与消息推送）
	wecomAPI := &v1.WeComAPI{}
	api.GET("/wecom/callback", wecomAPI.Callback)
	api.POST("/wecom/callback", wecomAPI.Callback)

	// ========================
	// 需登录路由
	// ========================
	orderAPI := &v1.ProductionOrderAPI{}
	authorized := api.Group("")
	authorized.Use(middleware.Auth())
	{
		// 认证
		authorized.GET("/auth/me", authAPI.Me)
		authorized.POST("/auth/change-password", authAPI.ChangePassword)

		// ====================
		// 生产单管理
		// ====================
		authorized.GET("/orders", orderAPI.List)
		authorized.POST("/orders", middleware.RequireRole("boss", "merchandiser"), orderAPI.Create)
		authorized.GET("/orders/:id", orderAPI.Get)
		authorized.PUT("/orders/:id", middleware.RequireRole("boss", "merchandiser"), orderAPI.Update)
		authorized.DELETE("/orders/:id", middleware.RequireRole("boss"), orderAPI.Delete)
		authorized.POST("/orders/:id/confirm", orderAPI.Confirm)        // 所有人都可确认
		authorized.POST("/orders/:id/rollback", middleware.RequireRole("boss", "merchandiser"), orderAPI.Rollback) // 流程退回上一步（纠错）
		authorized.POST("/orders/:id/line-draft", middleware.RequireRole("boss", "merchandiser"), orderAPI.UploadLineDraft)
		authorized.POST("/orders/:id/sample-image", orderAPI.UploadSampleImage) // 所有人都可上传打样图
		authorized.POST("/uploads/artwork", middleware.RequireRole("boss", "merchandiser"), orderAPI.UploadArtwork)

		// 我的待确认
		authorized.GET("/my-confirmations", orderAPI.MyConfirmations)

	// 发货单（内含单价与收款账户信息，仅办公角色可导出）
	shippingAPI := &v1.ShippingAPI{}
	authorized.GET("/orders/:id/shipping", middleware.RequireRole("boss", "merchandiser"), shippingAPI.Export)

		// ====================
		// 打样版本
		// ====================
		sampleAPI := &v1.SampleVersionAPI{}
		authorized.GET("/orders/:id/samples", sampleAPI.ListByOrder)
		authorized.POST("/orders/:id/samples", middleware.RequireRole("boss", "merchandiser"), sampleAPI.Create)
		authorized.DELETE("/orders/:id/samples/:sid", middleware.RequireRole("boss"), sampleAPI.Delete)

		// ====================
		// 状态日志
		// ====================
		statusLogAPI := &v1.StatusLogAPI{}
		authorized.GET("/orders/:id/status-logs", statusLogAPI.ListByOrder)

		// ====================
		// 生产看板
		// ====================
		dashboardAPI := &v1.DashboardAPI{}
		authorized.GET("/dashboard/overview", dashboardAPI.Overview)

		// ====================
		// 客户管理
		// ====================
		customerAPI := &v1.CustomerAPI{}
		authorized.GET("/customers", customerAPI.List)
		authorized.GET("/customers/all", customerAPI.All) // 全量轻量列表（筛选下拉）
		authorized.GET("/customers/:id", customerAPI.Get)
		authorized.POST("/customers", middleware.RequireRole("boss", "merchandiser"), customerAPI.Create)
		authorized.PUT("/customers/:id", middleware.RequireRole("boss", "merchandiser"), customerAPI.Update)
		authorized.DELETE("/customers/:id", middleware.RequireRole("boss"), customerAPI.Delete)

		// ====================
		// 人员管理
		// ====================
		machineAPI := &v1.MachineAPI{}
		authorized.GET("/machines", machineAPI.List)
		authorized.GET("/machines/:id", machineAPI.Get)
		authorized.POST("/machines", middleware.RequireRole("boss", "merchandiser"), machineAPI.Create)
		authorized.PUT("/machines/:id", middleware.RequireRole("boss", "merchandiser"), machineAPI.Update)
		authorized.DELETE("/machines/:id", middleware.RequireRole("boss"), machineAPI.Delete)

		// ====================
		// 材料管理
		// ====================
		materialAPI := &v1.MaterialAPI{}
		authorized.GET("/materials", materialAPI.List)
		authorized.GET("/materials/:id", materialAPI.Get)
		authorized.POST("/materials", middleware.RequireRole("boss", "merchandiser"), materialAPI.Create)
		authorized.PUT("/materials/:id", middleware.RequireRole("boss", "merchandiser"), materialAPI.Update)
		authorized.DELETE("/materials/:id", middleware.RequireRole("boss"), materialAPI.Delete)

	userAPI := &v1.UserAPI{}
	authorized.GET("/users", middleware.RequireRole("boss"), userAPI.List)
	authorized.GET("/users/:id", middleware.RequireRole("boss"), userAPI.Get)
	authorized.POST("/users", middleware.RequireRole("boss"), userAPI.Create)
	authorized.PUT("/users/:id", middleware.RequireRole("boss"), userAPI.Update)
	authorized.DELETE("/users/:id", middleware.RequireRole("boss"), userAPI.Delete)
	authorized.DELETE("/users/:id/force", middleware.RequireRole("boss"), userAPI.ForceDelete)

	// ====================
	// 企业微信通知配置（仅管理员）
	// ====================
	authorized.GET("/wecom/contacts", middleware.RequireRole("boss"), wecomAPI.Contacts)
	authorized.GET("/wecom/notifications", middleware.RequireRole("boss"), wecomAPI.GetNotificationRules)
	authorized.PUT("/wecom/notifications", middleware.RequireRole("boss"), wecomAPI.SaveNotificationRules)
	authorized.GET("/wecom/hidden", middleware.RequireRole("boss"), wecomAPI.ListHiddenContacts)
	authorized.POST("/wecom/hidden", middleware.RequireRole("boss"), wecomAPI.HideContact)
	authorized.DELETE("/wecom/hidden/:userid", middleware.RequireRole("boss"), wecomAPI.UnhideContact)
	}
}
