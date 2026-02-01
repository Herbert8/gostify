# Justfile（https://github.com/casey/just）
# Go 项目任务编排脚本

set shell := ["bash", "-cu"]
set dotenv-load := true

# ---------- 变量 ----------
project_name := `basename "$PWD"`
BINARY := env_var_or_default("BINARY", "app")
version := env_var_or_default("VERSION", `git describe --tags --dirty --always 2>/dev/null || echo "0.0.0-dev"`)
date := env_var_or_default("BUILD_TIME", `date -u '+%Y-%m-%d %H:%M:%S +0000'`)
ldflags := "-s -w -X 'main.version={{version}}' -X 'main.buildTime={{date}}'"

# 默认任务（help）
default: help

# 显示命令列表和功能说明
help:
	@just -l

# 运行项目（带版本和时间信息）
run:
	go run -ldflags="{{ldflags}}" ./cmd/app

# 构建可执行文件到 build/
build:
	mkdir -p build
	go build -ldflags "{{ldflags}}" -o build/gostify ./cmd/app
	@echo "✅ 构建完成: bin/{{BINARY}}"

# 执行单元测试（含 race 检查）
test:
	go test -race -v ./...

# 代码格式化
fmt:
	go fmt ./...

# 静态分析（内置 vet）
vet:
	go vet ./...

# 使用 staticcheck 进行更深入的静态检查
lint:
	@if command -v staticcheck >/dev/null 2>&1; then 		staticcheck ./... ; 	else 		echo "⚠️  staticcheck 未安装，跳过（安装见 https://staticcheck.io）"; 	fi

# 整理 go.mod/go.sum
tidy:
	go mod tidy

# 执行 go generate
gen:
	go generate ./...

# 清理构建输出（bin/ dist/）
clean:
	rm -rf bin dist
	@echo "🧹 已清理: bin/ dist/"

# 一键执行 fmt、vet、lint、test
ci:
	@echo "🚀 Running CI checks..."
	just fmt vet lint test

# 使用 goreleaser 本地构建 当前系统 可执行文件
gr-build:
	@if command -v goreleaser >/dev/null 2>&1; then 		goreleaser build --clean --snapshot --single-target ; 	else 		echo "⚠️ goreleaser 未安装，请参考 https://goreleaser.com/install/"; exit 1; 	fi

# 使用 goreleaser 本地构建 多系统 可执行文件
gr-build-all:
	@if command -v goreleaser >/dev/null 2>&1; then 		goreleaser build --clean --snapshot ; 	else 		echo "⚠️ goreleaser 未安装，请参考 https://goreleaser.com/install/"; exit 1; 	fi

# 使用 goreleaser 打包多平台版本（不发布）
gr-snapshot:
	@if command -v goreleaser >/dev/null 2>&1; then 		goreleaser release --snapshot --skip-publish --clean ; 	else 		echo "⚠️ goreleaser 未安装，请参考 https://goreleaser.com/install/"; exit 1; 	fi

# 发布正式版本（需配置令牌）
gr-release:
	@if command -v goreleaser >/dev/null 2>&1; then 		goreleaser release --clean ; 	else 		echo "⚠️ goreleaser 未安装，请参考 https://goreleaser.com/install/"; exit 1; 	fi

# 打印当前变量值（调试用）
print-ldflags:
	@echo "{{ldflags}}"

# 查看编译注入的 ldflags
print-vars:
	@echo "project_name = {{project_name}}"
	@echo "BINARY       = {{BINARY}}"
	@echo "version      = {{version}}"
	@echo "date         = {{date}}"