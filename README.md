# alert-webhook-ding

## 项目结构

```
.
├── config/
│   ├── config.go       # 配置结构体和加载逻辑
│   └── watcher.go      # 配置文件监听器
├── handlers/
│   └── handlers.go     # HTTP 请求处理器
├── routes/
│   └── routes.go       # 路由配置
├── config.yaml         # 主配置文件
├── config.prod.yaml    # 生产环境配置
├── .env.example        # 环境变量示例
├── go.mod             # Go 模块文件
├── main.go            # 主程序入口
├── README.md          # 项目说明
├── VIPER_EXAMPLES.md  # Viper 详细使用示例
└── logs/              # 日志目录
```

## 快速开始

### 1. 安装依赖
```bash
go mod tidy
```

### 2. 运行应用
```bash
# 使用默认配置
go run main.go

# 使用环境变量
AWD_SERVER_PORT=8099 go run main.go

# 使用生产环境配置
AWD_ENVIRONMENT=production go run main.go
```

### 3. 测试接口
```bash
# 健康检查
curl http://localhost:8080/health

# 获取配置信息
curl http://localhost:8080/api/v1/config

# 获取数据库配置
curl http://localhost:8080/api/v1/config/database

# 获取功能开关
curl http://localhost:8080/api/v1/config/features

# 动态更新日志级别
curl -X PUT http://localhost:8080/api/v1/config/log-level \
  -H "Content-Type: application/json" \
  -d '{"level": "debug"}'
```

## 配置

### 1. 多配置源
- **配置文件**: `config.yaml` (主配置)
- **环境配置**: `config.prod.yaml` (生产环境)
- **环境变量**: `AWD_*` 前缀的环境变量
- **默认值**: 代码中设置的默认值

### 2. 配置优先级
1. 环境变量 (最高优先级)
2. 环境特定配置文件
3. 主配置文件
4. 默认值 (最低优先级)

### 3. 环境变量映射
```bash
# 配置项 -> 环境变量
server.port -> AWD_SERVER_PORT
database.host -> AWD_DATABASE_HOST
jwt.secret -> AWD_JWT_SECRET
```

### 4. 配置热更新
开发环境下修改 `config.yaml` 文件，应用会自动重新加载配置。

## 配置示例

### 环境变量配置
```bash
# 创建 .env 文件
cp .env.example .env

# 或直接设置环境变量
export AWD_SERVER_PORT=8099
export AWD_DATABASE_HOST=localhost
export AWD_LOG_LEVEL=debug
```

### 生产环境部署
```bash
# 设置生产环境
export AWD_ENVIRONMENT=production

# 启动应用
go run main.go
```

## API 接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/v1/config` | 获取完整配置 |
| GET | `/api/v1/config/database` | 获取数据库配置 |
| GET | `/api/v1/config/features` | 获取功能开关 |
| PUT | `/api/v1/config/log-level` | 更新日志级别 |
