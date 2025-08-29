# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 复制go.mod和go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制公共代码
COPY common/ ./common/

# 复制订单服务代码
COPY order-service/ ./order-service/

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./order-service

# 运行阶段
FROM alpine:latest

# 安装ca证书和时区数据
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 复制配置文件
COPY order-service/config-kae.yaml ./config.yaml

# 暴露端口
EXPOSE 8083 8003

# 运行应用
CMD ["./main"]
