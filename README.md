# Golang Backend Application

一个使用 Gin 框架构建的企业级 Golang 后端应用，集成了 Swagger 文档、结构化日志、配置管理等功能。

## 项目结构

```
.
├── cmd/
│   └── server/          # 应用入口
├── config/              # 配置文件
├── internal/            # 内部包
│   ├── handler/         # HTTP 处理器
│   ├── service/         # 业务逻辑层
│   ├── repository/      # 数据访问层
│   ├── middleware/      # 中间件
│   └── model/          # 数据模型
├── pkg/                # 公共包
│   ├── utils/          # 工具函数
│   └── logger/         # 日志包
├── docs/               # Swagger 文档
├── api/                # API 定义
├── .env                # 环境变量
├── config.yaml         # 配置文件
└── Makefile           # 构建脚本
```

## 快速开始

### 1. 安装依赖
```bash
make deps
```

### 2. 生成 Swagger 文档
```bash
make swagger
```

### 3. 运行应用
```bash
make run
```

### 4. 开发模式（热重载）
```bash
make dev
```

## 构建和部署

### 构建应用
```bash
make build
```

### 运行测试
```bash
make test
```

### 代码格式化
```bash
make fmt
```

## API 文档

启动应用后，访问 Swagger 文档：
- http://localhost:8080/swagger/index.html

## API 端点

### 公开接口（无需认证）
- `GET /api/v1/health` - 健康检查
- `GET /api/v1/ping` - 简单测试端点

### 认证接口
- `POST /api/v1/auth/login` - 用户登录

### 受保护接口（需要 JWT 认证）
- `GET /api/v1/auth/profile` - 获取用户信息
- `GET /api/v1/protected/example` - 受保护的示例接口

## 认证说明

### 登录获取 Token
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "password"
  }'
```

### 使用 Token 访问受保护接口
```bash
curl -X GET http://localhost:8080/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 测试账号
- 用户名: `admin`, 密码: `password` (管理员角色)
- 用户名: `user`, 密码: `password` (普通用户角色)

## 配置管理

应用支持多种配置方式，优先级从高到低：

1. **环境变量** (前缀: `APP_`)
2. **配置文件** (`config/config.yaml`)
3. **默认值**

### 环境变量示例
```bash
APP_SERVER_PORT=8080
APP_DATABASE_HOST=localhost
APP_LOGGER_LEVEL=info
```

### 主要配置项

#### 服务器配置
- `APP_SERVER_HOST` - 服务器地址 (默认: 0.0.0.0)
- `APP_SERVER_PORT` - 服务器端口 (默认: 8080)
- `APP_SERVER_MODE` - 运行模式 (debug/release)

#### 数据库配置
- `APP_DATABASE_DRIVER` - 数据库驱动
- `APP_DATABASE_HOST` - 数据库地址
- `APP_DATABASE_PORT` - 数据库端口
- `APP_DATABASE_USERNAME` - 用户名
- `APP_DATABASE_PASSWORD` - 密码

#### 日志配置
- `APP_LOGGER_LEVEL` - 日志级别 (debug/info/warn/error)
- `APP_LOGGER_FORMAT` - 日志格式 (json/text)

## 开发工具

### 安装开发工具
```bash
make install-tools
```

包含：
- `swag` - Swagger 文档生成
- `air` - 热重载工具
- `golangci-lint` - 代码检查工具

## 功能特性

- ✅ RESTful API 设计
- ✅ Swagger API 文档
- ✅ 结构化日志
- ✅ 配置管理 (环境变量 + 配置文件)
- ✅ 中间件支持 (CORS, 日志, 恢复)
- ✅ 优雅关闭
- ✅ 热重载开发
- ✅ 清晰的项目结构## Swa
gger 认证配置

1. 访问 Swagger 文档：http://localhost:8080/swagger/index.html
2. 点击右上角的 "Authorize" 按钮
3. 在弹出的对话框中输入：`Bearer YOUR_JWT_TOKEN`
4. 点击 "Authorize" 确认
5. 现在可以测试需要认证的 API 接口

### 获取测试 Token 的步骤：
1. 在 Swagger 中找到 `/api/v1/auth/login` 接口
2. 点击 "Try it out"
3. 输入测试账号信息：
   ```json
   {
     "username": "admin",
     "password": "password"
   }
   ```
4. 执行请求，复制返回的 `token` 字段
5. 使用该 token 进行全局认证设置