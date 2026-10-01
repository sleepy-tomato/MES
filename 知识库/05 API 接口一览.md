---
tags: [API, 技术]
updated: 2026-10-01
---

# 05 API 接口一览

> 上级：[[首页]] ｜ 相邻：[[03 系统架构]]
> 与 `server/router/router.go` 逐一核对（2026-10-01）。角色标注 = `RequireRole`；未标注 = 仅需登录。

## 约定

- 前缀 `/api`；认证方式 `Authorization: Bearer <JWT>`
- 统一响应：`{"code": 0, "msg": "success", "data": ...}`，错误时 code=HTTP 状态码、msg 为中文提示
- 分页：`page` + `page_size`，**page_size ≤ 100，超限或非法一律按 10**（`utils.GetPage`）→ 需要全量下拉的用 `/customers/all`
- 登录限流：同 用户名+IP 连续失败 5 次锁 15 分钟 → HTTP 429
- 并发推进冲突 → HTTP 409；已完单推进/已完单外状态异常 → HTTP 400 中文提示

## 公开路由

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /auth/login | 登录 → JWT |
| GET/POST | /wecom/callback | 企微回调：URL 握手验证（echostr AES 解密回显）+ 消息接收（当前不处理） |

## 认证

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /auth/me | 当前用户信息 |
| POST | /auth/change-password | 修改密码 |

## 生产订单

| 方法 | 路径 | 角色 | 说明 |
|------|------|------|------|
| GET | /orders | — | 列表：keyword / customer_id / status / need_cutting / 分页；加急置顶 |
| POST | /orders | boss, merchandiser | 建单（校验客户存在；订单号可指定） |
| GET | /orders/:id | — | 详情（含客户/机器关联） |
| PUT | /orders/:id | boss, merchandiser | 编辑（**支持改客户**） |
| DELETE | /orders/:id | boss | 删除（已完单也可删）；级联软删 + 清理磁盘文件 |
| POST | /orders/:id/confirm | — | 确认推进（行锁 + seenStatus 校验；触发企微通知） |
| POST | /orders/:id/rollback | boss, merchandiser | 退回上一步（写日志 + 退回通知） |
| POST | /orders/:id/line-draft | boss, merchandiser | 上传线稿 |
| POST | /orders/:id/sample-image | — | 上传打样图（自动建打样版本） |
| POST | /uploads/artwork | boss, merchandiser | 上传图稿（≤50MB，格式校验） |
| GET | /my-confirmations | — | 我的待确认（支持 customer_id 等筛选） |
| GET | /orders/:id/shipping | boss, merchandiser | 导出发货单 Excel（含单价/收款账户；工人 403） |

## 打样版本 / 状态日志

| 方法 | 路径 | 角色 | 说明 |
|------|------|------|------|
| GET | /orders/:id/samples | — | 版本列表 |
| POST | /orders/:id/samples | boss, merchandiser | 建版本 |
| DELETE | /orders/:id/samples/:sid | boss | 删版本 |
| GET | /orders/:id/status-logs | — | 状态时间线 |

## 看板

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /dashboard/overview | 指标卡 + 趋势 + 状态分布 + 最近订单 |

## 基础数据 CRUD

| 资源 | 路径 | 读 | 写 | 删 |
|------|------|----|----|----|
| 客户 | /customers、/customers/all（全量轻量）、/customers/:id | 登录即可 | boss, merchandiser | boss |
| 机器 | /machines… | 登录即可 | boss, merchandiser | boss |
| 材料 | /materials… | 登录即可 | boss, merchandiser | boss |
| 人员 | /users…（含 /users/:id/force 物理删除） | boss | boss | boss |

客户创建/改名有防呆：去首尾空格、拒空白、拒重名（软删不占名）。

## 企业微信配置（均 boss）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /wecom/contacts | 拉企微通讯录（user/list，应用可见范围） |
| GET / PUT | /wecom/notifications | 读 / 整体替换通知规则（event_key × wecom_userid） |
| GET / POST | /wecom/hidden | 隐藏名单列表 / 隐藏（同时清掉该成员的规则） |
| DELETE | /wecom/hidden/:userid | 取消隐藏 |

通知环节 key（13 个）与推送链路见 [[07 企业微信集成]]。

## 已删除的接口（勿再引用）

`GET /orders/:id/qrcode`、`GET /scan/:orderNo`（2026-09-13 随扫码/二维码功能下线）；丝网相关 screenExport（2026-09-14）。
