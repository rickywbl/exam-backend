FROM golang:1.21-alpine AS builder

WORKDIR /app

# 配置 Go 代理（使用国内镜像）
ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.org

# 安装必要的工具
RUN apk add --no-cache git gcc musl-dev

# 复制所有代码
COPY . .

# 下载依赖并构建
RUN go mod download
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server/main.go

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 配置时区
ENV TZ=Asia/Shanghai
RUN apk --no-cache add ca-certificates tzdata

# 复制二进制文件和配置
COPY --from=builder /app/main .
COPY --from=builder /app/configs/config.yaml ./configs/

# 暴露端口
EXPOSE 8080

# 启动服务
CMD ["./main"]
