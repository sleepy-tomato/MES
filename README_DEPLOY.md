# MES 印花生产管理系统 — 部署交付指南

## 📦 三种部署方式

| 方式 | 难度 | 适用场景 | 时间 |
|------|------|----------|------|
| **Docker Compose** ⭐推荐 | 低 | 任何系统（Win/Mac/Linux） | 5 分钟 |
| Linux 手动部署 | 中 | Ubuntu/Debian 生产服务器 | 15 分钟 |
| Windows 手动部署 | 中 | Windows 开发/测试 | 10 分钟 |

---

## 🐳 方式一：Docker Compose 一键部署（推荐）

### 前置条件
- 安装 [Docker Desktop](https://www.docker.com/products/docker-desktop) 或 Docker Engine 24+
- 确保 `docker compose` 命令可用

### 步骤

```bash
# 1. 进入项目目录
cd MES

# 2. 一键启动所有服务（PostgreSQL + Go后端 + Nginx）
docker compose up -d

# 3. 等待 30 秒服务初始化，然后访问
# http://localhost
```

### 常用命令

```bash
docker compose up -d         # 启动
docker compose down          # 停止
docker compose logs -f       # 查看日志
docker compose restart       # 重启
docker compose down -v       # 停止并删除数据（⚠️ 会清空数据库）
```

### 访问控制台
- 地址：`http://localhost`
- 账号：`admin` / 密码：`123456`

### Docker 架构

```
用户浏览器
    │
    ▼
┌──────────┐     ┌──────────────┐     ┌────────────┐
│  Nginx   │────▶│  Go 后端     │────▶│ PostgreSQL │
│  :80     │     │  :8080       │     │  :5432     │
│  静态文件  │     │  API 服务    │     │  数据库     │
└──────────┘     └──────────────┘     └────────────┘
```

---

## 🐧 方式二：Linux 手动部署

### 环境
- Ubuntu 22.04 / Debian 12
- 2核4G 以上

### 1. 安装依赖

```bash
# PostgreSQL 16
sudo apt update
sudo apt install -y postgresql postgresql-contrib

# Nginx
sudo apt install -y nginx

# 创建数据库
sudo -u postgres psql -c "CREATE DATABASE mes;"
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'your-secure-password';"
```

### 2. 部署后端

```bash
# 创建目录
sudo mkdir -p /opt/mes/{uploads,backups,logs}

# 复制文件到服务器
cd MES
sudo cp server/mes-server /opt/mes/
sudo cp server/config.yaml /opt/mes/

# ⚠️ 编辑配置，修改数据库密码和 JWT secret
sudo nano /opt/mes/config.yaml

# 注册系统服务
sudo cp deploy/mes.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable mes-server
sudo systemctl start mes-server

# 检查状态
sudo systemctl status mes-server
```

### 3. 部署前端

```bash
# 复制构建好的前端文件
sudo mkdir -p /opt/mes/web/dist
sudo cp -r web/dist/* /opt/mes/web/dist/
```

### 4. 配置 Nginx

```bash
sudo cp deploy/nginx.conf /etc/nginx/sites-available/mes
sudo ln -s /etc/nginx/sites-available/mes /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 5. 自动备份

```bash
sudo cp deploy/backup.sh /opt/mes/
sudo chmod +x /opt/mes/backup.sh

# 添加定时任务（每天凌晨3点备份）
(sudo crontab -l 2>/dev/null; echo "0 3 * * * /opt/mes/backup.sh") | sudo crontab -
```

---

## 🪟 方式三：Windows 手动部署

### 前置条件
- 安装 [PostgreSQL 16](https://www.enterprisedb.com/downloads/postgresql-postgresql-downloads)
- 安装 [Nginx for Windows](https://nginx.org/en/download.html)

### 步骤

```powershell
# 1. PostgreSQL 安装后创建数据库
# 打开 pgAdmin 或命令行：
createdb -U postgres mes

# 2. 编辑配置文件
notepad server\config.yaml
# 确保 db.password 与你的 PostgreSQL 密码一致

# 3. 启动后端
cd server
mes-server.exe

# 4. 配置 Nginx（编辑 nginx.conf，参考 deploy/nginx.conf）
# 启动 Nginx
start nginx

# 5. 访问 http://localhost
```

---

## 🔧 配置说明

### config.yaml 关键配置

```yaml
server:
  port: 8080                    # 后端端口
  mode: release                 # debug/release/test

db:
  host: 127.0.0.1              # 数据库地址（Docker: postgres）
  port: 5432
  user: postgres
  password: postgres            # ⚠️ 生产环境务必修改
  dbname: mes

jwt:
  secret: change-this-secret    # ⚠️ 生产环境务必修改为随机字符串
  expire_hours: 24              # 登录有效期

upload:
  path: ./uploads               # 文件上传目录
  max_size: 50                  # MB
```

---

## 👥 默认账号

| 用户名 | 密码 | 角色 | 说明 |
|--------|------|------|------|
| admin | 123456 | boss | 管理员（所有权限） |
| scheduler | 123456 | scheduler | 排程员 |
| merchandiser | 123456 | merchandiser | 跟单员 |
| worker1 | 123456 | worker | 工人张三 |
| worker2 | 123456 | worker | 工人李四 |

> ⚠️ 生产环境请立即修改默认密码！

---

## 📂 交付文件清单

```
MES/
├── server/
│   ├── mes-server.exe         # Go 后端编译好的二进制（Windows）
│   ├── config.yaml            # 默认配置（本地开发）
│   ├── config.docker.yaml     # Docker 环境配置
│   └── Dockerfile             # 后端 Docker 镜像
├── web/
│   └── dist/                  # 前端编译产物（静态文件）
├── deploy/
│   ├── nginx.conf             # Nginx 配置模板
│   ├── mes.service            # Systemd 服务定义
│   └── backup.sh              # 数据库自动备份脚本
├── docker/
│   └── nginx.conf             # Docker Nginx 配置
├── docker-compose.yml         # Docker 一键编排
├── README_DEPLOY.md           # 本文件
└── DESIGN.md                  # 系统设计文档
```

---

## ❓ 常见问题

**Q: 启动后访问不了？**
```bash
# Docker: 检查容器状态
docker compose ps
docker compose logs server

# Linux: 检查服务状态
sudo systemctl status mes-server
sudo nginx -t

# 检查端口
netstat -tlnp | grep -E '80|8080|5432'
```

**Q: 数据库连接失败？**
- 确认 PostgreSQL 服务已启动
- 检查 `config.yaml` 中数据库配置是否正确
- Docker 环境：`docker compose logs postgres`

**Q: 如何更新前端？**
```bash
cd web && npm run build
# Docker: docker compose build nginx && docker compose up -d --force-recreate nginx
# Linux: sudo cp -r web/dist/* /opt/mes/web/dist/
```

**Q: 如何迁移到新服务器？**
```bash
# 导出数据库
pg_dump -U postgres mes > mes_backup.sql

# 在新服务器导入
psql -U postgres -c "CREATE DATABASE mes;"
psql -U postgres mes < mes_backup.sql

# 复制 uploads 目录
scp -r /opt/mes/uploads user@new-server:/opt/mes/uploads
```
