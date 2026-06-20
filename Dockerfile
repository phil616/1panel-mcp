# syntax=docker/dockerfile:1

# 第一阶段：使用与 go.mod toolchain 一致的 Go 版本编译程序。
FROM golang:1.23.7-alpine AS builder

WORKDIR /src

# 先复制依赖清单并下载依赖，以充分利用 Docker 构建缓存。
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并构建不依赖 CGO 的静态二进制。
# VERSION、COMMIT 和 BUILD_DATE 可在构建时通过 --build-arg 注入，
# 未指定时会使用适合本地构建的默认值。
COPY . .
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${BUILD_DATE}" \
    -o /out/mcp-1panel-go .

# 第二阶段：仅保留运行程序所需的最小环境。
# ca-certificates 用于访问启用了 HTTPS 的 1Panel API。
FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && addgroup -S mcp \
    && adduser -S -G mcp mcp

COPY --from=builder /out/mcp-1panel-go /usr/local/bin/mcp-1panel-go

# 使用非 root 用户运行，减少容器被利用后的权限范围。
USER mcp

# 该端口用于 MCP Streamable HTTP 服务。
# EXPOSE 只作为镜像元数据，运行时仍需使用 -p 映射端口。
EXPOSE 8000

# 1Panel 地址和 API Key 应在运行时注入，不要写入镜像：
#   ONEPANEL_HOST=https://panel.example.com
#   ONEPANEL_API_KEY=your-api-key
#
# 默认暴露标准 MCP Streamable HTTP 端点：
#   http://<容器地址>:8000/mcp
ENTRYPOINT ["/usr/local/bin/mcp-1panel-go"]
CMD ["-transport", "streamable-http", "-addr", "http://0.0.0.0:8000/mcp"]
