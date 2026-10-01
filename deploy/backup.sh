#!/bin/bash
# MES 数据库自动备份脚本
# 用法: ./backup.sh
# 定时: crontab -e → 0 3 * * * /opt/mes/deploy/backup.sh

BACKUP_DIR="/opt/mes/backups"
DB_NAME="mes"
DB_USER="postgres"
KEEP_DAYS=30  # 保留最近30天

mkdir -p "$BACKUP_DIR"

FILENAME="mes_backup_$(date +%Y%m%d_%H%M%S).sql.gz"
pg_dump -U "$DB_USER" "$DB_NAME" | gzip > "$BACKUP_DIR/$FILENAME"

# 删除超过 KEEP_DAYS 的旧备份
find "$BACKUP_DIR" -name "*.sql.gz" -mtime +$KEEP_DAYS -delete

echo "[$(date)] Backup completed: $FILENAME"
