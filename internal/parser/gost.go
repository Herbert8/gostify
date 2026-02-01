package parser

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// GOSTConfig 表示完整的 GOST 配置结构
type GOSTConfig struct {
	Services []GOSTService `yaml:"services"`
	Chains   []GOSTChain   `yaml:"chains"`
}

// GOSTService 表示 GOST 服务配置
type GOSTService struct {
	Name     string       `yaml:"name"`
	Addr     string       `yaml:"addr"`
	Handler  GOSTHandler  `yaml:"handler"`
	Listener GOSTListener `yaml:"listener"`
}

// GOSTHandler 表示处理器配置
type GOSTHandler struct {
	Type  string `yaml:"type"`
	Chain string `yaml:"chain,omitempty"`
}

// GOSTListener 表示监听器配置
type GOSTListener struct {
	Type string `yaml:"type"`
}

// GOSTChain 表示代理链配置
type GOSTChain struct {
	Name string    `yaml:"name"`
	Hops []GOSTHop `yaml:"hops"`
}

// GOSTHop 表示链中的一跳
type GOSTHop struct {
	Name  string     `yaml:"name"`
	Nodes []GOSTNode `yaml:"nodes"`
}

// GOSTNode 表示节点配置
type GOSTNode struct {
	Name      string        `yaml:"name"`
	Addr      string        `yaml:"addr"`
	Connector GOSTConnector `yaml:"connector"`
	Dialer    GOSTDialer    `yaml:"dialer"`
}

// GOSTConnector 表示连接器配置
type GOSTConnector struct {
	Type string          `yaml:"type"`
	Auth *GOSTAuthConfig `yaml:"auth,omitempty"`
}

// GOSTAuthConfig 表示认证配置
type GOSTAuthConfig struct {
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
}

// GOSTDialer 表示拨号器配置
type GOSTDialer struct {
	Type string         `yaml:"type"`
	TLS  *GOSTTLSConfig `yaml:"tls,omitempty"`
}

// GOSTTLSConfig 表示 GOST 的 TLS 配置
type GOSTTLSConfig struct {
	ServerName string `yaml:"serverName,omitempty"`
}

// LoadGOSTConfig 从给定路径加载 GOST 配置文件
// 并将其解析为 GOSTConfig 结构体
func LoadGOSTConfig(filePath string) (*GOSTConfig, error) {
	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 将 YAML 数据解析为 GOSTConfig 结构体
	var config GOSTConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// LoadGOSTConfigFromString 从 YAML 字符串加载 GOST 配置
// 并将其解析为 GOSTConfig 结构体
func LoadGOSTConfigFromString(yamlStr string) (*GOSTConfig, error) {
	var config GOSTConfig
	if err := yaml.Unmarshal([]byte(yamlStr), &config); err != nil {
		return nil, fmt.Errorf("failed to parse config string: %w", err)
	}

	return &config, nil
}

// ToYAML 将配置转换回 YAML 字符串
func (c *GOSTConfig) ToYAML() (string, error) {
	data, err := yaml.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}
	return string(data), nil
}

// Validate 检查 GOST 配置是否有效
func (c *GOSTConfig) Validate() error {
	if len(c.Services) == 0 {
		return fmt.Errorf("no services defined")
	}

	for i, service := range c.Services {
		if service.Name == "" {
			return fmt.Errorf("service %d: missing name", i)
		}
		if service.Addr == "" {
			return fmt.Errorf("service %s: missing address", service.Name)
		}
	}

	return nil
}

// GetServiceByName 返回匹配名称的服务，未找到时返回 nil
func (c *GOSTConfig) GetServiceByName(name string) *GOSTService {
	for _, service := range c.Services {
		if service.Name == name {
			return &service
		}
	}
	return nil
}

// GetChainByName 返回匹配名称的代理链，未找到时返回 nil
func (c *GOSTConfig) GetChainByName(name string) *GOSTChain {
	for _, chain := range c.Chains {
		if chain.Name == name {
			return &chain
		}
	}
	return nil
}

// GetNodeByName 搜索所有代理链并返回匹配名称的节点，未找到时返回 nil
func (c *GOSTConfig) GetNodeByName(name string) *GOSTNode {
	for _, chain := range c.Chains {
		for _, hop := range chain.Hops {
			for _, node := range hop.Nodes {
				if node.Name == name {
					return &node
				}
			}
		}
	}
	return nil
}

// CountNodes 返回所有代理链中的节点总数
func (c *GOSTConfig) CountNodes() int {
	count := 0
	for _, chain := range c.Chains {
		for _, hop := range chain.Hops {
			count += len(hop.Nodes)
		}
	}
	return count
}

// CountHops 返回所有代理链中的跳数总数
func (c *GOSTConfig) CountHops() int {
	count := 0
	for _, chain := range c.Chains {
		count += len(chain.Hops)
	}
	return count
}

// GetNodesByConnectorType 返回匹配指定连接器类型的所有节点
func (c *GOSTConfig) GetNodesByConnectorType(connectorType string) []GOSTNode {
	var result []GOSTNode
	for _, chain := range c.Chains {
		for _, hop := range chain.Hops {
			for _, node := range hop.Nodes {
				if node.Connector.Type == connectorType {
					result = append(result, node)
				}
			}
		}
	}
	return result
}

// GetShadowsocksNodes 返回所有 shadowsocks 类型的节点（连接器类型: ss）
func (c *GOSTConfig) GetShadowsocksNodes() []GOSTNode {
	return c.GetNodesByConnectorType("ss")
}

// SaveToFile 将 GOST 配置保存到指定文件
func (c *GOSTConfig) SaveToFile(filePath string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
