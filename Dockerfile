# 第一阶段: 构建可执行文件
FROM golang:1.25-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制 go mod 和 sum 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建可执行文件
RUN CGO_ENABLED=0 GOOS=linux go build -o main .


# 第二阶段: 构建一个小镜像
FROM alpine:3.21

RUN apk --no-cache add ca-certificates

WORKDIR /app/

# 从 builder 阶段复制编译好的可执行文件
COPY --from=builder /app/main .

## COPY ./templates ./templates

# 暴露端口
EXPOSE 8080

# 运行
CMD ["./main"]  
