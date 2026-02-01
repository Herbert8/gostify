# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

Gostify 是一个用于解析 sing-box 和 GOST 配置文件的 Go 库，提供配置解析、验证和查询功能。

## 常用命令

### 构建和运行
```bash
# 运行主程序（sing-box 解析示例）
just run
# 或
go run -ldflags="-s -w -X 'main.version=dev' -X 'main.buildTime=$(date -u '+%Y-%m-%d %H:%M:%S +0000')'" ./cmd/app

# 构建可执行文件
just build

# 运行 GOST 解析示例
go run examples/gost_example.go examples/gost.yaml
```

### 测试和代码质量
```bash
# 运行所有测试
just test
# 或
go test -race -v ./...

# 运行特定包的测试
go test -race -v ./internal/parser/...

# 运行特定测试函数
go test -race -v ./internal/parser/... -run TestLoadConfig

# 代码格式化
just fmt

# 静态分析
go vet ./...

# 使用 staticcheck 进行深度检查
just lint

# 一键执行所有检查（fmt、vet、lint、test）
just ci
```

### 依赖管理
```bash
# 整理 go.mod/go.sum
just tidy

# 生成代码
just gen
```

### GoReleaser（用于打包发布）
```bash
# 本地构建当前系统可执行文件
just gr-build

# 本地构建多系统可执行文件
just gr-build-all

# 本地打包多平台版本（不发布）
just gr-snapshot

# 发布正式版本（需配置令牌）
just gr-release
```

### 清理
```bash
# 清理构建输出
just clean
```

## 代码架构

### 核心模块 (`internal/parser/`)

该目录包含所有解析器代码，是项目的核心：

- **`singbox.go`**: 定义 sing-box 配置的数据结构
  - `Config`: 主配置结构（当前只包含 `Outbounds`）
  - `Outbound`: 出站配置（支持 Trojan、Shadowsocks、Selector、URLTest、Direct 等）
  - `TLS`: TLS 配置

- **`parser.go`**: sing-box 配置的加载和查询方法
  - `LoadConfig()`: 从文件加载 JSON 配置
  - `LoadConfigFromString()`: 从字符串加载配置
  - `GetOutboundsByType()`: 按类型获取出站
  - `GetOutboundByTag()`: 按标签获取出站
  - `GetTrojanOutbounds()`, `GetShadowsocksOutbounds()` 等：特定类型的便捷方法
  - `Validate()`: 配置验证

- **`gost.go`**: GOST 配置的数据结构和解析
  - `GOSTConfig`: GOST 主配置结构（Services、Chains）
  - `GOSTService`: 服务配置
  - `GOSTChain`: 代理链配置
  - `GOSTNode`: 节点配置（包含 Connector、Dialer、TLS 等）
  - `LoadGOSTConfig()`, `LoadGOSTConfigFromString()`: 加载配置
  - `GetServiceByName()`, `GetChainByName()`, `GetNodeByName()`: 查询方法
  - `GetNodesByConnectorType()`, `GetShadowsocksNodes()`: 按类型筛选节点

- **`converter.go`**: 配置转换（目前为空，用于 sing-box 到 GOST 的转换）

### 程序入口点

- **`cmd/app/app.go`**: 主程序，演示 sing-box 配置解析
  - 使用 `examples/singbox.json` 作为示例配置
  - 展示各种查询方法和统计功能

### 示例代码 (`examples/`)

- **`parser_example.go`**: sing-box 解析示例函数
- **`gost_example.go`**: GOST 解析示例函数
- **`parse_example_test.go`**, **`gost_example_test.go`**: 示例测试

### 依赖

- `gopkg.in/yaml.v3`: 用于 GOST YAML 配置解析

## 开发注意事项

### Go 版本
项目使用 Go 1.25.5

### 代码风格
- 使用标准库的 `encoding/json` 处理 JSON
- 使用 `gopkg.in/yaml.v3` 处理 YAML
- 所有配置结构都支持序列化回 JSON/YAML（`ToJSON()`, `ToYAML()`）

### 测试配置文件
- `examples/singbox.json`: sing-box 示例配置
- `examples/gost.yaml`: GOST 示例配置

### 扩展功能时
如需添加新的配置类型支持：
1. 在对应的 `singbox.go` 或 `gost.go` 中添加数据结构
2. 在 `parser.go` 或 `gost.go` 中添加查询方法
3. 在示例文件中添加使用示例
