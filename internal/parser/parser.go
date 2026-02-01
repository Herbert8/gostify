package parser

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadSingBoxConfig 从给定路径加载 Sing-box 配置文件
// 并将其解析为 SingBoxConfig 结构体
func LoadSingBoxConfig(filePath string) (*SingBoxConfig, error) {
	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 将 JSON 数据解析为 SingBoxConfig 结构体
	var config SingBoxConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// LoadSingBoxConfigFromString 从 JSON 字符串加载 Sing-box 配置
// 并将其解析为 SingBoxConfig 结构体
func LoadSingBoxConfigFromString(jsonStr string) (*SingBoxConfig, error) {
	var config SingBoxConfig
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		return nil, fmt.Errorf("failed to parse config string: %w", err)
	}

	return &config, nil
}

// GetOutboundsByType 返回指定类型的所有出站
func (c *SingBoxConfig) GetOutboundsByType(outboundType string) []Outbound {
	var result []Outbound
	for _, outbound := range c.Outbounds {
		if outbound.Type == outboundType {
			result = append(result, outbound)
		}
	}
	return result
}

// GetOutboundByTag 返回匹配标签的出站，未找到时返回 nil
func (c *SingBoxConfig) GetOutboundByTag(tag string) *Outbound {
	for _, outbound := range c.Outbounds {
		if outbound.Tag == tag {
			return &outbound
		}
	}
	return nil
}

// GetTrojanOutbounds 返回所有 Trojan 类型的出站
func (c *SingBoxConfig) GetTrojanOutbounds() []Outbound {
	return c.GetOutboundsByType("trojan")
}

// GetShadowsocksOutbounds 返回所有 Shadowsocks 类型的出站
func (c *SingBoxConfig) GetShadowsocksOutbounds() []Outbound {
	return c.GetOutboundsByType("shadowsocks")
}

// GetSelectorOutbounds 返回所有 selector 类型的出站
func (c *SingBoxConfig) GetSelectorOutbounds() []Outbound {
	return c.GetOutboundsByType("selector")
}

// GetURLTestOutbounds 返回所有 urltest 类型的出站
func (c *SingBoxConfig) GetURLTestOutbounds() []Outbound {
	return c.GetOutboundsByType("urltest")
}

// Count 返回出站总数
func (c *SingBoxConfig) Count() int {
	return len(c.Outbounds)
}

// ToJSON 将配置转换回 JSON 字符串
func (c *SingBoxConfig) ToJSON() (string, error) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}
	return string(data), nil
}

// Validate 检查配置是否有效
func (c *SingBoxConfig) Validate() error {
	if len(c.Outbounds) == 0 {
		return fmt.Errorf("no outbounds defined")
	}

	return nil
}
