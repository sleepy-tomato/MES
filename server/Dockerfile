# 第一阶段：编译 Go 后端
FROM golang:1.25-alpine AS builder

WORKDIR /build

# 国内镜像加速（可选）
# ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# 版本号由 compose build args 传入（Makefile 里取 git describe）
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X mes-server/global.Version=${VERSION}" -o mes-server .

# 第二阶段：最小运行镜像
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata curl \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

WORKDIR /opt/mes

COPY --from=builder /build/mes-server .
COPY config.docker.yaml config.yaml
COPY docs/ docs/

RUN mkdir -p /data/uploads /data/backups /var/log/mes

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

# 启动前修复上传目录权限，确保 nginx 容器可读取
CMD ["sh", "-c", "chmod -R 755 /data/uploads 2>/dev/null; exec ./mes-server"]
