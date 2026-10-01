# MES 印花生产管理系统 - 部署指南

## 1. 环境要求

- Ubuntu Server 22.04
- PostgreSQL 16
- Nginx 1.18+
- 2核4G 云服务器

## 2. 安装依赖

```bash
# PostgreSQL
sudo apt install postgresql postgresql-contrib
sudo -u postgres psql -c "CREATE DATABASE mes;"
sudo -u postgres psql -c "ALTER USER postgres PASSWORD 'your-password';"

# Nginx
sudo apt install nginx
```

## 3. 部署后端

```bash
# 上传二进制文件
scp server/mes-server root@your-server:/opt/mes/

# 上传配置文件
scp server/config.yaml root@your-server:/opt/mes/

# 创建目录
mkdir -p /opt/mes/{uploads,backups,logs}

# 修改 config.yaml 中的数据库密码和 JWT secret

# 启动服务（使用 systemd）
sudo cp deploy/mes.service /etc/systemd/system/
sudo systemctl enable mes-server
sudo systemctl start mes-server
```

## 4. 部署前端

```bash
# 本地构建
cd web && npm run build

# 上传到服务器
scp -r dist/* root@your-server:/opt/mes/web/dist/
```

## 5. 配置 Nginx

```bash
sudo cp deploy/nginx.conf /etc/nginx/sites-available/mes
sudo ln -s /etc/nginx/sites-available/mes /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
```

## 6. 配置备份

```bash
chmod +x deploy/backup.sh
# 添加到 crontab，每天凌晨3点执行
(crontab -l 2>/dev/null; echo "0 3 * * * /opt/mes/deploy/backup.sh") | crontab -
```

## 7. 默认登录

- 地址：`http://your-server`
- 用户名：`admin`
- 密码：`123456`

## 8. 查看日志

```bash
journalctl -u mes-server -f          # 后端日志
tail -f /var/log/nginx/access.log    # Nginx 访问日志
```
