# AGENTS.md — MES 印花生产管理系统

## 项目概述
印花厂轻量 MES：建单 → 生产流转 → 出货完单，电脑/手机浏览器双端。
技术栈：Go (Gin+GORM) + PostgreSQL 16 ｜ Vue 3 + Vite + Element Plus ｜ Nginx + Docker Compose。
**已在生产运行**（三容器部署）。所有"是什么"的问题先查 `知识库/`。

## 知识库路由（先读这里，不要猜）
| 要做的事 | 先读 |
|---|---|
| 了解功能/页面/权限 | 知识库/01 功能说明.md（现状权威版） |
| 改流程/状态机 | 知识库/02 业务流程与状态机.md + server/service/status_service.go |
| 改表/写查询 | 知识库/04 数据模型.md（含 GORM 踩坑） |
| 加接口 | 知识库/05 API 接口一览.md（与 router.go 逐一核对过） |
| 部署/重启/备份 | 知识库/06 部署与运维.md |
| 企微通知 | 知识库/07 企业微信集成.md |
| 仓库里每个目录是什么 | 知识库/11 文件索引.md |

## 常用命令
- 本地起后端：`make dev-server` ｜ 前端：`make dev-web`
- **改动后必跑**：`make check`（= go vet + go test + 前端构建烟测，见 Makefile）
- 本地构建：`make build` ｜ Docker 全栈：`make docker-up`
- 数据库备份：`make backup-db`

## MUST（必须）
1. 任何代码改动后跑 `make check`，不绿不算完成
2. 完成一次变更 = 代码 commit + `知识库/09 变更历史.md` 加一行 + 同步受影响的知识库笔记（项目既有纪律）
3. 状态机相关改动必须有对应单测（server/service/status_service_test.go）
4. 改表前读知识库/04 的 GORM 踩坑记录（bool default 零值坑等）

## MUST NOT（红线，违反即停手汇报）
1. **禁止任何 ssh / scp / sshpass 到生产服务器（<生产IP>）**——生产操作只能由用户人工执行
2. **禁止修改 `server/config.docker.yaml` 的密钥类字段**——该文件 COPY 进镜像；真实生产密钥只存在于服务器（compose 的 JWT_SECRET 环境变量），严禁把服务器配置同步回仓库（2026-10-01 刚发生过密钥随仓库泄露的 P0 事件）
3. 禁止改动 `.obsidian/`、`docs/存档/`、`知识库/12 安全排查与清理记录.md`（历史台账）
4. 禁止把 `admin/123456` 或任何测试账密写入新文档/新代码
5. 禁止"顺手修复"知识库里已记录但未排期的行为（如 `production_done` 无删除守卫、状态记录操作人口径）——每项都有上下文，见知识库/10
6. 禁止提交 `node_modules/`、`web/dist/`、`*.exe`、日志与备份文件

## Clock-in / Clock-out
- Clock-in：读本文件 → 读 `知识库/10 已知问题与待办.md`（当前在做什么）→ `make check` 确认起点是绿的
- Clock-out：`make check` 绿 → 更新 `知识库/09` 与 `知识库/10` → commit（message 先说为什么，再说改了什么）→ 一次 commit 只做一件事

## 上下文告警
`知识库/` 多数单篇 ≤150 行，可直接读；但 `docs/问题排查报告-20260910.md` 是 40+ 节的长文档，
只在 09 变更历史给出 §号需要追明细时按节查，不要整读。
