.PHONY: dev build test docker-up docker-down deploy check check-web

# 一键验证（clock-in/out 与每次改动后必跑）
check: check-server check-web
	@echo "==== CHECK PASSED ===="

check-server:
	cd server && go vet ./...
	cd server && go test ./...

check-web:
	cd web && npm run build

# 本地开发
dev-server:
	cd server && go run .

dev-web:
	cd web && npm run dev

# 编译
build-server:
	cd server && go build -ldflags="-s -w" -o mes-server .

build-web:
	cd web && npm run build

build: build-server build-web

# 测试
test:
	cd server && go test ./... -v

# Docker
docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f

docker-rebuild:
	docker compose build --no-cache
	docker compose up -d

# 生产部署（Linux）
deploy-server:
	sudo cp server/mes-server /opt/mes/
	sudo cp server/config.yaml /opt/mes/
	sudo systemctl restart mes-server

deploy-web:
	sudo cp -r web/dist/* /opt/mes/web/dist/
	sudo nginx -t && sudo systemctl reload nginx

deploy: deploy-server deploy-web

# 备份数据库
backup-db:
	pg_dump -U postgres mes | gzip > backups/mes_$$(date +%Y%m%d_%H%M%S).sql.gz
