# Gostify - 配置文件解析器

Gostify 是一个用于解析 sing-box 和 GOST 配置文件的 Go 库。

## 功能

- ✅ 解析 sing-box JSON 配置文件
- ✅ 解析 GOST YAML 配置文件
- ✅ 提供便捷的查询方法
- ✅ 配置验证
- ✅ 序列化回 JSON/YAML

## Sing-box 配置解析

### 基本用法

```go
import "gostify/internal/parser"

// 从文件加载
config, err := parser.LoadConfig("path/to/config.json")
if err != nil {
    log.Fatal(err)
}

// 验证配置
if err := config.Validate(); err != nil {
    log.Fatal(err)
}

// 从字符串加载
config, err := parser.LoadConfigFromString(jsonString)
```

### 查询方法

```go
// 获取特定类型的出站
trojanOutbounds := config.GetTrojanOutbounds()
shadowsocksOutbounds := config.GetShadowsocksOutbounds()
selectorOutbounds := config.GetSelectorOutbounds()

// 按标签查找
outbound := config.GetOutboundByTag("tag-name")
inbound := config.GetInboundByTag("socks-in")

// DNS 配置
dnsServer := config.GetDNSServerByTag("remote")
ruleSet := config.GetRuleSetByTag("geoip-cn")

// 统计
totalOutbounds := config.Count()
```

### 配置结构

```go
type Config struct {
    Log          *Log
    DNS          *DNS
    Inbounds     []Inbound
    Outbounds    []Outbound
    Route        *Route
    Experimental *Experimental
}
```

## GOST 配置解析

### 基本用法

```go
import "gostify/internal/parser"

// 从文件加载
config, err := parser.LoadGOSTConfig("path/to/config.yaml")
if err != nil {
    log.Fatal(err)
}

// 验证配置
if err := config.Validate(); err != nil {
    log.Fatal(err)
}

// 从字符串加载
config, err := parser.LoadGOSTConfigFromString(yamlString)
```

### 查询方法

```go
// 按名称查找
service := config.GetServiceByName("service-0")
chain := config.GetChainByName("chain-0")
node := config.GetNodeByName("node-0")

// 获取特定类型的节点
ssNodes := config.GetShadowsocksNodes()
allNodes := config.GetNodesByConnectorType("ss")

// 统计
totalNodes := config.CountNodes()
totalHops := config.CountHops()
```

### 配置结构

```go
type GOSTConfig struct {
    Services []GOSTService
    Chains   []GOSTChain
}
```

## 示例

运行示例程序:

```bash
# Sing-box 示例
go run cmd/app/app.go

# GOST 示例
go run examples/gost_example.go
```

## 测试

使用提供的配置文件测试:

```bash
# 测试 sing-box 解析器
go run cmd/app/app.go

# 测试 GOST 解析器
go run examples/gost_example.go
```

## 支持的功能

### Sing-box
- ✅ Outbounds (Trojan, Shadowsocks, Selector, URLTest, Direct)
- ✅ Inbounds (TUN, SOCKS, Mixed)
- ✅ DNS 配置 (服务器、规则、FakeIP)
- ✅ 路由规则和规则集
- ✅ 实验性功能 (Clash API, Cache File)

### GOST
- ✅ Services (TCP 监听器)
- ✅ Chains (多跳代理链)
- ✅ Nodes (Shadowsocks 节点)
- ✅ 认证配置
- ✅ TLS 配置

## 许可证

MIT License
