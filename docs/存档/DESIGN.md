# MES 纺织品印花生产管理系统 — 技术架构与开发计划

## 一、项目概述

- **名称**：MES 印花生产管理系统
- **技术栈**：Go 1.22 + Gin | Vue 3 + Vite + Element Plus | PostgreSQL 16
- **甘特图**：jordium-gantt-vue3（MIT 协议，内置 Resource View，Vue3 + TS 原生）
- **移动端**：H5 响应式网页（同一套 Vue 代码自适应）
- **部署**：Go 编译为单二进制文件 + 静态资源，Nginx 反向代理
- **设计参考**：
  - 后端骨架参考 [gin-vue-admin](https://github.com/flipped-aurora/gin-vue-admin)（24.7k Stars，Go+Gin+Vue3 社区最成熟脚手架）
  - 甘特图选型参考 jordium-gantt-vue3 的 Resource View 能力
  - MES 业务流程参考 [free-mes](https://github.com/metaxk-company/free-mes) 等开源项目

---

## 二、项目目录结构

```
MES/
├── server/                     # Go 后端（参考 gin-vue-admin 成熟骨架）
│   ├── main.go                 # 入口
│   ├── go.mod
│   ├── config.docker.yaml      # Docker 环境配置
│   ├── config.yaml             # 默认配置文件
│   ├── config/                 # 配置结构体 + Viper 读取
│   │   └── config.go
│   ├── core/                   # 服务器核心初始化
│   │   ├── server.go           # Gin 引擎创建 + 中间件注册
│   │   ├── zap.go              # Zap 结构化日志初始化
│   │   └── viper.go            # Viper 配置读取（支持热加载）
│   ├── global/                 # 全局单例（DB、CONFIG、LOG）
│   │   └── global.go
│   ├── initialize/             # 初始化编排（按依赖顺序启动）
│   │   ├── gorm.go             # GORM + PostgreSQL 连接
│   │   ├── router.go           # 路由注册
│   │   └── cron.go             # 定时任务（数据库备份等）
│   ├── api/v1/                 # API v1 处理器（按模块分目录）
│   │   ├── auth.go
│   │   ├── order.go
│   │   ├── schedule.go
│   │   ├── dashboard.go
│   │   ├── report_work.go
│   │   ├── heat_param.go
│   │   ├── sample.go
│   │   ├── statistics.go
│   │   └── setting.go
│   ├── middleware/
│   │   ├── auth.go             # JWT 鉴权（预留 Casbin RBAC 接口）
│   │   ├── cors.go             # 跨域
│   │   ├── logger.go           # 请求日志（Zap）
│   │   └── casbin.go           # Casbin RBAC（第二阶段启用）
│   ├── model/                  # 数据模型 + request/response DTO
│   │   ├── base.go             # 通用字段（ID, CreatedAt, UpdatedAt）
│   │   ├── customer.go
│   │   ├── order.go
│   │   ├── work_order.go
│   │   ├── equipment.go
│   │   ├── user.go
│   │   ├── process_template.go
│   │   ├── heat_param.go
│   │   ├── archived_sample.go
│   │   ├── work_report.go
│   │   ├── request/            # 请求参数 DTO
│   │   ├── response/           # 响应结构 DTO
│   │   └── migration.go        # 自动建表
│   ├── router/
│   │   └── router.go           # 路由分组 + 权限绑定
│   ├── service/                # 业务逻辑层
│   │   ├── order_service.go
│   │   ├── schedule_service.go
│   │   ├── conflict_detector.go  # 产能冲突检测引擎
│   │   ├── report_service.go
│   │   ├── sample_service.go
│   │   └── statistics_service.go
│   ├── utils/
│   │   ├── jwt.go
│   │   ├── excel.go            # Excel 导出（excelize）
│   │   ├── qrcode.go           # 二维码生成
│   │   ├── file.go             # 文件上传处理
│   │   └── response.go         # 统一响应封装
│   └── docs/                   # Swagger 自动生成文档（swaggo）
│
├── web/                        # Vue 3 前端（参考 gin-vue-admin 前端工程化）
│   ├── package.json
│   ├── vite.config.ts
│   ├── index.html
│   ├── src/
│   │   ├── main.ts
│   │   ├── App.vue
│   │   ├── core/               # 全局配置
│   │   │   └── axios.ts        # Axios 实例 + 拦截器（Token注入、错误处理）
│   │   ├── router/
│   │   │   └── index.ts        # 动态路由 + 权限守卫
│   │   ├── api/                # 后端 API 封装（按模块拆分）
│   │   │   ├── order.ts
│   │   │   ├── schedule.ts
│   │   │   └── ...
│   │   ├── pinia/              # 状态管理（Pinia 按模块拆分 store）
│   │   │   ├── user.ts
│   │   │   ├── order.ts
│   │   │   └── ...
│   │   ├── views/              # 页面组件
│   │   │   ├── Login.vue
│   │   │   ├── order/
│   │   │   │   ├── OrderList.vue
│   │   │   │   └── OrderForm.vue
│   │   │   ├── schedule/
│   │   │   │   ├── GanttView.vue      # 甘特图排程主页面（jordium-gantt-vue3）
│   │   │   │   └── SchedulePanel.vue  # 排程侧边栏
│   │   │   ├── dashboard/
│   │   │   │   └── Dashboard.vue
│   │   │   ├── report/
│   │   │   │   ├── ReportScan.vue     # 扫码报工页（移动端重点）
│   │   │   │   └── ReportList.vue
│   │   │   ├── statistics/
│   │   │   │   └── Statistics.vue
│   │   │   └── setting/
│   │   │       ├── EquipmentList.vue
│   │   │       ├── CustomerList.vue
│   │   │       └── UserList.vue
│   │   ├── components/         # 通用组件
│   │   │   ├── AppLayout.vue   # 主布局（侧边栏+顶栏+内容区）
│   │   │   ├── OrderStatusTag.vue
│   │   │   ├── FileUpload.vue
│   │   │   └── charts/         # ECharts 图表组件（数据大屏用）
│   │   ├── directive/          # 自定义指令
│   │   │   └── permission.ts   # 权限指令 v-permission（预留）
│   │   ├── composables/        # 组合式函数
│   │   │   └── useAuth.ts
│   │   ├── plugin/             # 插件注册（ECharts 等）
│   │   └── utils/
│   │       └── constants.ts    # 状态枚举、工序名称等常量
│   └── public/
│       └── favicon.ico
│
├── uploads/                    # 上传文件存储目录
├── backups/                    # 数据库备份目录
├── config.yaml                 # 配置文件
└── DESIGN.md                   # 本设计文档
```

---

## 三、数据库设计（PostgreSQL）

### 3.1 表结构总览（13 张表）

```sql
-- ============================================================
-- 1. users  用户/员工
-- ============================================================
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    real_name     VARCHAR(50)  NOT NULL,          -- 真实姓名
    role          VARCHAR(20)  NOT NULL DEFAULT 'worker',  -- boss/scheduler/merchandiser/worker
    phone         VARCHAR(20),
    wechat_id     VARCHAR(50),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 2. customers  客户
-- ============================================================
CREATE TABLE customers (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,
    contact       VARCHAR(50),
    phone         VARCHAR(30),
    preferences   JSONB        DEFAULT '{}',     -- 常用工艺偏好等
    notes         TEXT,
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 3. equipment  设备
-- ============================================================
CREATE TABLE equipment (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,          -- 设备名称
    type          VARCHAR(50)  NOT NULL,          -- digital_printer/screen_printer/roller_press/flat_press
    code          VARCHAR(50)  NOT NULL UNIQUE,   -- 编号（如"数码印花机-3号"）
    status        VARCHAR(20)  NOT NULL DEFAULT 'active',  -- active/disabled/maintenance
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 4. process_templates  工序模板
-- ============================================================
CREATE TABLE process_templates (
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(100) NOT NULL,          -- 模板名称
    line_type     VARCHAR(20)  NOT NULL,          -- digital/screen
    order_type    VARCHAR(20)  NOT NULL,          -- new/repeat
    step_order    INT          NOT NULL,          -- 工序序号（1,2,3...）
    step_name     VARCHAR(50)  NOT NULL,          -- 工序名称（绘稿/打样/客户确色...）
    requires_first_piece BOOLEAN DEFAULT FALSE,   -- 是否需要首件确认
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- 预设数据（4条模板）：
-- 数码线新单: 绘稿(1)→打样(2)→客户确色(3)→复现(4)→首件确认(5)→量产(6)→热转印(7)→品检出货(8)
-- 丝印线新单: 绘稿(1)→开板打样(2)→客户确色(3)→开板调色(4)→复现(5)→首件确认(6)→量产(7)→品检(8)→裁切包装(9)
-- 数码线翻单: 调档(1)→核对颜色规格(2)→调色(3)→首件确认(4)→量产(5)→热转印(6)→品检(7)→发货(8)
-- 丝印线翻单: 调档(1)→核对颜色规格(2)→开板(3)→调色(4)→首件确认(5)→量产(6)→品检(7)→裁切包装(8)→包装发货(9)

-- ============================================================
-- 5. orders  订单
-- ============================================================
CREATE TABLE orders (
    id              SERIAL PRIMARY KEY,
    order_no        VARCHAR(30)  NOT NULL UNIQUE, -- 订单号（自动生成：YYYYMMDD-XXX）
    customer_id     INT          NOT NULL REFERENCES customers(id),
    product_name    VARCHAR(200) NOT NULL,         -- 产品名称
    product_code    VARCHAR(100),                  -- 产品编号/图案编号（用于翻单匹配）
    quantity        INT          NOT NULL,
    line_type       VARCHAR(20)  NOT NULL,         -- digital/screen
    order_type      VARCHAR(20)  NOT NULL DEFAULT 'new',  -- new/repeat
    repeat_source_id INT         REFERENCES archived_samples(id),  -- 翻单来源留样
    status          VARCHAR(30)  NOT NULL DEFAULT 'pending',       -- 见状态枚举
    color_requirement VARCHAR(200),                -- 颜色要求（潘通色号）
    spec_size       VARCHAR(200),                  -- 规格尺寸
    special_process TEXT,                          -- 特殊工艺备注
    is_rush         BOOLEAN      NOT NULL DEFAULT FALSE,
    delivery_date   DATE,                          -- 交期
    material_ready  BOOLEAN      DEFAULT FALSE,    -- 客户材料是否到位（热转印用）
    created_by      INT          REFERENCES users(id),
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- 订单状态枚举（新单）：
-- pending → drawing → sampling → color_confirm → reproduction → first_piece → mass_production → post_process → quality_check → shipped
-- 订单状态枚举（翻单）：
-- pending → archive_retrieval → verify → (plate_open) → color_adjust → first_piece → mass_production → post_process → quality_check → shipped

-- ============================================================
-- 6. order_attachments  订单附件
-- ============================================================
CREATE TABLE order_attachments (
    id            SERIAL PRIMARY KEY,
    order_id      INT          NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    file_name     VARCHAR(255) NOT NULL,
    file_path     VARCHAR(500) NOT NULL,
    file_type     VARCHAR(20),                   -- ai/psd/pdf/jpg/png
    uploaded_by   INT          REFERENCES users(id),
    created_at    TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 7. work_orders  工单（排程核心表）
-- ============================================================
CREATE TABLE work_orders (
    id              SERIAL PRIMARY KEY,
    order_id        INT          NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    step_name       VARCHAR(50)  NOT NULL,        -- 工序名称
    step_order      INT          NOT NULL,        -- 工序序号
    equipment_id    INT          REFERENCES equipment(id),
    assigned_to     INT          REFERENCES users(id),  -- 指派工人
    status          VARCHAR(20)  NOT NULL DEFAULT 'pending',  -- pending/in_progress/completed/abnormal
    planned_start   TIMESTAMP,                    -- 计划开始时间（排程结果）
    planned_end     TIMESTAMP,                    -- 计划结束时间（排程结果）
    actual_start    TIMESTAMP,                    -- 实际开始时间（报工）
    actual_end      TIMESTAMP,                    -- 实际结束时间（报工）
    sort_order      INT          NOT NULL DEFAULT 0,  -- 排程拖拽排序用
    prev_step_id    INT          REFERENCES work_orders(id),  -- 前置工序（用于自动通知）
    is_first_piece  BOOLEAN      DEFAULT FALSE,   -- 是否首件确认工序
    first_piece_result VARCHAR(20),               -- pass/need_adjust/null
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 8. work_reports  报工记录
-- ============================================================
CREATE TABLE work_reports (
    id              SERIAL PRIMARY KEY,
    work_order_id   INT          NOT NULL REFERENCES work_orders(id),
    reported_by     INT          NOT NULL REFERENCES users(id),
    action          VARCHAR(20)  NOT NULL,        -- start/complete
    completed_qty   INT,                          -- 完成数量
    defect_qty      INT          DEFAULT 0,       -- 损耗数量
    defect_reason   TEXT,                         -- 异常备注
    reported_at     TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 9. first_piece_records  首件确认记录
-- ============================================================
CREATE TABLE first_piece_records (
    id              SERIAL PRIMARY KEY,
    work_order_id   INT          NOT NULL REFERENCES work_orders(id),
    result          VARCHAR(20)  NOT NULL,        -- pass/need_adjust
    photo_path      VARCHAR(500),                 -- 拍照上传路径
    confirm_by      INT          REFERENCES users(id),
    signature_path  VARCHAR(500),                 -- 电子签名图片
    notes           TEXT,
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 10. heat_transfer_params  热转印工艺参数
-- ============================================================
CREATE TABLE heat_transfer_params (
    id              SERIAL PRIMARY KEY,
    order_id        INT          REFERENCES orders(id),
    template_name   VARCHAR(100),                 -- 参数模板名（如"涤纶+滚筒+150℃"）
    is_template     BOOLEAN      DEFAULT FALSE,   -- 是否保存为模板
    equipment_id    INT          REFERENCES equipment(id),  -- 选用设备（滚筒/平板）
    temperature     DECIMAL(5,1),                 -- 温度 ℃
    speed           INT,                          -- 转速
    has_pressure    BOOLEAN      DEFAULT FALSE,   -- 是否加压
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 11. param_change_logs  参数变更日志
-- ============================================================
CREATE TABLE param_change_logs (
    id              SERIAL PRIMARY KEY,
    param_id        INT          NOT NULL REFERENCES heat_transfer_params(id),
    changed_by      INT          REFERENCES users(id),
    field_name      VARCHAR(50)  NOT NULL,
    old_value       VARCHAR(200),
    new_value       VARCHAR(200),
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 12. archived_samples  留样档案
-- ============================================================
CREATE TABLE archived_samples (
    id              SERIAL PRIMARY KEY,
    customer_id     INT          NOT NULL REFERENCES customers(id),
    product_name    VARCHAR(200) NOT NULL,
    product_code    VARCHAR(100),                  -- 图案编号
    version         INT          NOT NULL DEFAULT 1,
    is_confirmed    BOOLEAN      DEFAULT FALSE,   -- 是否为最终确认版
    image_path      VARCHAR(500),                 -- 打样图片
    pantone_color   VARCHAR(100),                 -- 潘通色号
    spec_size       VARCHAR(200),                 -- 规格尺寸
    param_snapshot  JSONB,                        -- 工艺参数快照
    confirmed_date  DATE,
    customer_sign   VARCHAR(500),                 -- 客户签名图路径
    expire_months   INT          DEFAULT 12,      -- 有效期月数
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 13. notifications  通知消息
-- ============================================================
CREATE TABLE notifications (
    id              SERIAL PRIMARY KEY,
    user_id         INT          NOT NULL REFERENCES users(id),
    title           VARCHAR(200) NOT NULL,
    content         TEXT,
    is_read         BOOLEAN      DEFAULT FALSE,
    related_order_id INT         REFERENCES orders(id),
    created_at      TIMESTAMP    NOT NULL DEFAULT NOW()
);
```

### 3.2 关键索引

```sql
-- 订单查询加速
CREATE INDEX idx_orders_customer ON orders(customer_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_date ON orders(created_at);
CREATE INDEX idx_orders_product ON orders(product_code);
CREATE INDEX idx_orders_rush ON orders(is_rush) WHERE is_rush = TRUE;

-- 工单排程加速
CREATE INDEX idx_work_orders_order ON work_orders(order_id);
CREATE INDEX idx_work_orders_equipment ON work_orders(equipment_id);
CREATE INDEX idx_work_orders_status ON work_orders(status);
CREATE INDEX idx_work_orders_time ON work_orders(planned_start, planned_end);
-- 产能冲突检测核心索引
CREATE INDEX idx_work_orders_equip_time ON work_orders(equipment_id, planned_start, planned_end) 
    WHERE equipment_id IS NOT NULL;

-- 留样检索
CREATE INDEX idx_samples_customer ON archived_samples(customer_id);
CREATE INDEX idx_samples_product ON archived_samples(product_code);
CREATE INDEX idx_samples_confirmed ON archived_samples(is_confirmed) WHERE is_confirmed = TRUE;

-- 报工查询
CREATE INDEX idx_reports_work_order ON work_reports(work_order_id);
CREATE INDEX idx_reports_date ON work_reports(reported_at);
```

---

## 四、API 接口设计

### 4.1 认证与权限

**分步策略**：第一阶段 JWT + role 字段简单判断；第二阶段接入 Casbin RBAC 实现细粒度权限（API 级 + 数据范围）。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 登录 → JWT token |
| POST | `/api/auth/change-password` | 修改密码 |
| GET | `/api/auth/me` | 当前用户信息（含角色+权限列表） |
| GET | `/api/auth/menus` | 当前用户可见菜单（动态路由用，第二阶段） |

### 4.2 订单管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/orders` | 订单列表（分页+搜索） |
| POST | `/api/orders` | 创建订单（含新单/翻单识别逻辑） |
| GET | `/api/orders/:id` | 订单详情（含所有工单） |
| PUT | `/api/orders/:id` | 更新订单 |
| DELETE | `/api/orders/:id` | 删除订单 |
| POST | `/api/orders/:id/attachments` | 上传附件 |
| DELETE | `/api/orders/:id/attachments/:aid` | 删除附件 |
| POST | `/api/orders/:id/confirm` | 客户确色通过 → 自动归档留样 |
| PUT | `/api/orders/:id/rush` | 标记/取消急单 |
| GET | `/api/orders/check-repeat` | 翻单检测（录入时调用） |

### 4.3 工单排程
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/work-orders` | 工单列表（按设备/订单/工人视角筛选） |
| POST | `/api/orders/:id/generate-work-orders` | 订单 → 自动拆分工单 |
| PUT | `/api/work-orders/:id/schedule` | 排程单个工单（拖拽后保存） |
| PUT | `/api/work-orders/batch-schedule` | 批量保存排程（拖拽后整体保存） |
| POST | `/api/schedule/check-conflict` | 产能冲突检测（保存前排程校验） |
| POST | `/api/schedule/rush-insert` | 急单插单（自动后移被影响的工单） |

### 4.4 生产看板
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/dashboard/overview` | 看板总览（在产工单数、延期数、今日完成数） |
| GET | `/api/dashboard/orders-progress` | 所有活跃订单进度 |
| GET | `/api/dashboard/abnormal` | 异常工单列表 |
| GET | `/api/notifications` | 当前用户通知列表 |
| PUT | `/api/notifications/:id/read` | 标记已读 |

### 4.5 工人报工
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/report/my-tasks` | 我的待办工单 |
| POST | `/api/report/start` | 开始工序 |
| POST | `/api/report/complete` | 完成工序（含数量/损耗/异常） |
| POST | `/api/report/first-piece` | 首件确认（含拍照+电子签名） |
| GET | `/api/work-orders/:id/qrcode` | 生成工单二维码 |

### 4.6 热转印参数
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/heat-params` | 参数列表（含模板） |
| POST | `/api/heat-params` | 新增参数/模板 |
| PUT | `/api/heat-params/:id` | 修改参数（触发变更日志） |
| GET | `/api/heat-params/templates` | 只查模板 |
| GET | `/api/heat-params/logs/:id` | 参数变更日志 |

### 4.7 留样档案
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/samples` | 留样列表（按客户/产品搜索） |
| GET | `/api/samples/:id` | 留样详情 |
| POST | `/api/samples/from-order/:orderId` | 从订单生成留样 |
| PUT | `/api/samples/:id` | 更新留样 |
| GET | `/api/samples/expiring` | 即将过期的留样列表 |

### 4.8 统计报表
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/statistics/monthly-summary` | 月度汇总 |
| GET | `/api/statistics/production` | 产量统计 |
| GET | `/api/statistics/defect` | 损耗统计 |
| GET | `/api/statistics/delivery-rate` | 交付准时率 |
| GET | `/api/statistics/repeat-frequency` | 翻单频率 |
| GET | `/api/export/billing` | 导出请款单 Excel |
| GET | `/api/export/monthly-report` | 导出月报 Excel |
| GET | `/api/export/wages` | 导出计件工资表 |

### 4.9 基础设置
| 方法 | 路径 | 说明 |
|------|------|------|
| GET/POST/PUT/DELETE | `/api/settings/equipment` | 设备 CRUD |
| GET/POST/PUT/DELETE | `/api/settings/customers` | 客户 CRUD |
| GET/POST/PUT/DELETE | `/api/settings/users` | 人员 CRUD |
| GET/POST/PUT/DELETE | `/api/settings/processes` | 工序字典 CRUD |
| GET/POST/PUT/DELETE | `/api/settings/process-templates` | 工序模板 CRUD |

---

## 五、前端路由与页面设计

```
/login                       登录页
/                            主布局 (AppLayout)

/orders                      订单列表
/orders/new                  新建订单（表单页）
/orders/:id                  订单详情（含工单列表+进度）

/schedule                    甘特图排程（核心页面）
/schedule?view=device        设备视角
/schedule?view=order         订单视角
/schedule?view=worker        工人视角

/dashboard                   生产进度看板

/report                      报工列表（PC端查看）
/report/scan                 扫码报工页（移动端核心页）
/report/scan/:workOrderId    扫码后直接跳转的报工页

/samples                     留样档案列表
/samples/:id                 留样详情

/heat-params                 热转印参数管理

/statistics                  数据统计看板

/settings/equipment          设备管理
/settings/customers          客户管理
/settings/users              人员管理
/settings/processes          工序字典
```

### 移动端适配策略

- 同一套 Vue 代码，CSS 媒体查询 + Element Plus 响应式组件
- 报工相关页面（`/report/scan`）优先适配移动端布局（大按钮、大字体）
- 甘特图页面仅桌面端使用（移动端不可见或降级为列表视图）
- 扫码使用 [html5-qrcode](https://github.com/mebjas/html5-qrcode) 库

---

## 六、jordium-gantt-vue3 甘特图集成方案

> 选用 [jordium-gantt-vue3](https://github.com/nelson820125/jordium-gantt-vue3)（MIT 协议），替代原 gantt-elastic。
> 核心优势：内置 Resource View（天然支持设备/订单/工人三视角切换）、虚拟滚动（万级工单不卡）、Vue3+TS 原生开发。

### 6.1 基本使用

```vue
<template>
  <div style="height: 600px;">
    <GanttChart 
      :tasks="ganttTasks" 
      :resources="equipmentList"
      :view-mode="currentView"  <!-- 'resource' | 'task' -->
      @task-change="handleTaskChange"
    />
  </div>
</template>

<script setup lang="ts">
import { GanttChart } from 'jordium-gantt-vue3'
import 'jordium-gantt-vue3/dist/assets/jordium-gantt-vue3.css'
</script>
```

### 6.2 数据适配

后端工单数据 → jordium-gantt-vue3 格式：

```typescript
// tasks: 每个工单 = 一个 task
const ganttTasks = workOrders.map(wo => ({
  id: wo.id,
  name: `[${wo.orderNo}] ${wo.productName} - ${wo.stepName}`,
  startDate: wo.planned_start,      // YYYY-MM-DD 或 ISO 字符串
  endDate: wo.planned_end,
  progress: statusProgress[wo.status],  // 0/50/100
  predecessor: wo.prevStepId ? [wo.prevStepId] : [],
  resource: wo.equipmentId,         // 绑定到设备资源
  // 自定义样式
  style: {
    barColor: wo.isRush ? '#ff4444' : statusColor[wo.status],
  }
}))

// resources: 设备/工人作为资源（纵轴）
const equipmentList = equipment.map(eq => ({
  id: eq.id,
  name: `${eq.name} (${eq.code})`,
}))

// 三视角切换：本质是切换传入的 resources 列表
// - 设备视角：resources = equipmentList
// - 工人视角：resources = workerList
// - 订单视角：viewMode = 'task'（按订单分组展示）
```

### 6.3 拖拽保存流程

```
用户拖拽/拉伸工单条
       │
       ▼
@task-change 事件触发 → 前端计算新的 planned_start / planned_end
       │
       ▼
调用 POST /api/schedule/check-conflict  ← 产能冲突检测
       │
   ┌───┴───┐
   │ 有冲突？ │
   └───┬───┘
   是  │  否
   ▼   │   ▼
甘特图  │  调用 PUT /api/work-orders/batch-schedule
标红   │  保存成功 → 刷新甘特图数据
提示   │
```

### 6.4 视图切换

jordium-gantt-vue3 内置 Resource View，只需切换传入数据即可：

| 视图 | resources 数据 | 说明 |
|------|---------------|------|
| 设备视角（默认） | 设备列表 | 看每台机排了什么活 |
| 订单视角 | viewMode='task' | 看这张单走到哪一步 |
| 工人视角 | 工人列表 | 看每个人今天要做什么 |

无需手动模拟 rows 分组 —— 组件原生支持资源维度的拖拽分配和任务排程。

---

## 七、核心业务逻辑实现

### 7.1 新单/翻单识别

```go
// 创建订单时的识别逻辑（service/order_service.go）
func (s *OrderService) IdentifyOrderType(customerID int, productCode string) (string, *ArchivedSample, error) {
    // 查询：同一客户 + 同一产品编号 + 有已确认留样
    sample, err := s.sampleRepo.FindConfirmed(customerID, productCode)
    if err != nil || sample == nil {
        return "new", nil, nil  // 新单
    }
    return "repeat", sample, nil  // 翻单，自动关联留样
}
```

### 7.2 工单拆分

```go
// 订单确认后 → 生成工单（service/schedule_service.go）
func (s *ScheduleService) GenerateWorkOrders(orderID int) ([]WorkOrder, error) {
    order := s.orderRepo.FindByID(orderID)
    
    // 根据 产线 + 新单/翻单 获取工序模板
    template := s.templateRepo.FindByLineAndType(order.LineType, order.OrderType)
    
    var workOrders []WorkOrder
    var prevID *int
    for _, step := range template.Steps {
        wo := WorkOrder{
            OrderID:       order.ID,
            StepName:      step.Name,
            StepOrder:     step.Order,
            Status:        "pending",
            IsFirstPiece:  step.RequiresFirstPiece,
        }
        if prevID != nil {
            wo.PrevStepID = prevID
        }
        s.workOrderRepo.Create(&wo)
        workOrders = append(workOrders, wo)
        prevID = &wo.ID
    }
    return workOrders, nil
}
```

### 7.3 产能冲突检测

```go
// service/conflict_detector.go
func (d *ConflictDetector) Check(equipmentID int, start, end time.Time, excludeWorkOrderID int) (bool, []WorkOrder) {
    // 查询同一设备、时间段重叠的工单
    conflicts := d.repo.FindOverlapping(equipmentID, start, end, excludeWorkOrderID)
    return len(conflicts) > 0, conflicts
}

// SQL:
// SELECT * FROM work_orders 
// WHERE equipment_id = $1 
//   AND id != $4
//   AND status != 'completed'
//   AND planned_start < $3 
//   AND planned_end > $2
```

### 7.4 首件确认驳回回退

```go
// 首件确认不通过 → 回退到前两个工序
func (s *ReportService) HandleFirstPieceReject(workOrderID int, reason string) error {
    wo := s.woRepo.FindByID(workOrderID)
    wo.Status = "abnormal"
    s.woRepo.Update(wo)
    
    // 找到"复现"或"调色"工序
    prevStep := s.woRepo.FindByOrderAndStep(wo.OrderID, wo.StepOrder - 2)
    prevStep.Status = "pending"  // 重置状态
  
    // 通知相关人员
    s.notifyService.Send(prevStep.AssignedTo, "首件确认被驳回，请重新生产", wo.OrderID)
    
    return nil
}
```

### 7.5 工序完成自动通知

```go
// 报工完成后触发
func (s *ReportService) AfterComplete(workOrderID int) error {
    wo := s.woRepo.FindByID(workOrderID)
    wo.Status = "completed"
    s.woRepo.Update(wo)
    
    // 通知下一道工序负责人
    nextStep := s.woRepo.FindNextStep(wo.OrderID, wo.StepOrder)
    if nextStep != nil {
        s.notifyService.Send(nextStep.AssignedTo, 
            fmt.Sprintf("[%s] 前道工序完成，请开始 [%s]", wo.StepName, nextStep.StepName),
            wo.OrderID)
    }
    
    // 所有工序完成 → 订单自动完成
    if nextStep == nil {
        s.orderRepo.UpdateStatus(wo.OrderID, "shipped")
    }
    
    return nil
}
```

---

## 八、文件存储方案

- 上传文件存储在 `./uploads/` 目录下
- 目录结构按年月分：`uploads/2025/06/`
- 文件命名：`{类型}_{UUID}.{后缀}` — 防止重名
- 图稿附件：支持 AI/PSD/PDF/JPG/PNG
- 首件确认照片、电子签名：存为 PNG
- Go 后端直接 serve `/uploads` 静态目录（或 Nginx 代理）

---

## 九、开发阶段计划

### 第一阶段：骨架搭建（3-4天）
1. 初始化 Go 项目（go mod init, gin 脚手架）
2. 初始化 Vue 3 项目（vite + element-plus + vue-router）
3. PostgreSQL 连接 + GORM 配置 + 自动建表
4. JWT 登录/权限中间件
5. AppLayout 主布局（侧边栏菜单 + 顶栏 + 路由切换）
6. 登录页面

### 第二阶段：基础数据管理（2-3天）
7. 设备管理 CRUD（前后端完整闭环）
8. 客户管理 CRUD
9. 人员管理 CRUD
10. 工序字典 + 工序模板管理

### 第三阶段：订单管理（3-4天）
11. 订单录入表单（含客户选择、附件上传、工艺路线选择）
12. 新单/翻单识别逻辑
13. 订单列表 + 搜索 + 排序
14. 订单详情页 + 状态流转
15. 急单标记

### 第四阶段：排程引擎（5-6天）
16. 工单拆分生成
17. jordium-gantt-vue3 集成 + 数据适配
18. 拖拽排程保存
19. 产能冲突检测 + 前端标红
20. 急单插单 + 自动后移
21. 设备/订单/工人三视角切换

### 第五阶段：看板 + 报工（4-5天）
22. 生产进度看板（总览 + 进度条 + 异常高亮）
23. 工单二维码生成
24. 手机扫码报工页（H5 + 摄像头扫码）
25. 报工提交（开始/完成 + 数量/损耗/异常）
26. 首件确认（拍照 + 电子签名 + 驳回回退）
27. 工序完成通知

### 第六阶段：工艺参数 + 留样（3-4天）
28. 热转印参数 CRUD + 模板管理
29. 参数变更日志
30. 留样自动归档 + 版本管理
31. 翻单一键调档
32. 留样有效期提醒

### 第七阶段：统计报表（2-3天）
33. 月度汇总 + 产量/损耗/准时率统计
34. Excel 导出（请款单 + 月报 + 工资表）
35. 翻单频率统计

### 第八阶段：移动端适配 + 部署（2-3天）
36. 报工页面移动端样式适配
37. Go 编译 + 静态文件嵌入
38. Nginx 配置 + 部署文档
39. 数据库自动备份脚本

**总预估**：24-32 天（单人开发）

---

## 十、关键 Go 依赖包

```
github.com/gin-gonic/gin              # Web 框架
github.com/gin-contrib/cors            # 跨域
gorm.io/gorm                           # ORM
gorm.io/driver/postgres                # PostgreSQL 驱动
github.com/golang-jwt/jwt/v5           # JWT 鉴权
github.com/casbin/casbin/v2            # RBAC 细粒度权限（第二阶段启用）
github.com/swaggo/swag                  # Swagger 文档自动生成
github.com/spf13/viper                  # 多环境配置 + 热加载
go.uber.org/zap                        # 高性能结构化日志
github.com/xuri/excelize/v2            # Excel 导出
github.com/skip2/go-qrcode             # 二维码生成
golang.org/x/crypto/bcrypt             # 密码加密
github.com/google/uuid                 # UUID 生成
```

## 十一、关键 Vue 依赖包

```
element-plus           # UI 组件库
vue-router             # 路由
pinia                  # 状态管理
axios                  # HTTP 请求
jordium-gantt-vue3     # 甘特图组件（内置 Resource View，MIT 协议）
html5-qrcode           # H5 扫码
echarts                # 图表（数据大屏、统计看板）
vue-echarts            # ECharts Vue3 封装
@vueuse/core           # 组合式工具
dayjs                  # 日期处理
html2canvas            # 电子签名截图
```

---

## 十二、后续可扩展方向

### 第一阶段已纳入（当前开发范围内）
- **Casbin RBAC 细粒度权限**：数据范围权限（工人只看自己工单、跟单员只看自己客户），代码预留接口，第二阶段启用

### 远期规划（暂不实现）
- 微信小程序（用 Uni-app 重写报工模块）
- 微信公众号消息推送（替代系统内通知）
- 多工厂/多租户支持
- 更复杂的排程算法（自动排程、遗传算法优化）
- 与 ERP 系统对接
- Docker 容器化部署
- Redis 缓存层（高并发场景下引入）
