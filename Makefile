.PHONY: build run test clean swagger deps

# 应用名称
APP_NAME=backend-app

# 构建目录
BUILD_DIR=build

# Go 相关命令
GO_CMD=go
GO_BUILD=$(GO_CMD) build
GO_CLEAN=$(GO_CMD) clean
GO_TEST=$(GO_CMD) test
GO_GET=$(GO_CMD) get
GO_MOD=$(GO_CMD) mod

# 默认目标
all: deps swagger build

# 安装依赖
deps:
	$(GO_MOD) download
	$(GO_MOD) tidy

# 生成 Swagger 文档
swagger:
	swag init -g cmd/server/main.go -o docs

# 构建应用
build:
	mkdir -p $(BUILD_DIR)
	$(GO_BUILD) -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go

# 运行应用
run:
	$(GO_CMD) run cmd/server/main.go

# 运行测试
test:
	$(GO_TEST) -v ./...

# 清理构建文件
clean:
	$(GO_CLEAN)
	rm -rf $(BUILD_DIR)
	rm -rf docs

# 开发模式运行（带热重载）
dev:
	air -c .air.toml

# 格式化代码
fmt:
	$(GO_CMD) fmt ./...

# 代码检查
lint:
	golangci-lint run

# 安装开发工具
install-tools:
	$(GO_GET) -u github.com/swaggo/swag/cmd/swag
	$(GO_GET) -u github.com/cosmtrek/air
	$(GO_GET) -u github.com/golangci/golangci-lint/cmd/golangci-lint