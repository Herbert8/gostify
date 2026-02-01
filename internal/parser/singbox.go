package parser

// SingBoxConfig 表示完整的 Sing-box 配置结构
type SingBoxConfig struct {
	Outbounds []Outbound `json:"outbounds"`
}

// Outbound 表示出站配置
type Outbound struct {
	Tag        string   `json:"tag,omitempty"`
	Type       string   `json:"type"`
	Server     string   `json:"server,omitempty"`
	ServerPort int      `json:"server_port,omitempty"`
	Password   string   `json:"password,omitempty"`
	Method     string   `json:"method,omitempty"`
	TLS        *TLS     `json:"tls,omitempty"`
	Default    string   `json:"default,omitempty"`
	Outbounds  []string `json:"outbounds,omitempty"`
}

// TLS 表示 TLS 配置
type TLS struct {
	Enabled    bool   `json:"enabled,omitempty"`
	ServerName string `json:"server_name,omitempty"`
	Insecure   bool   `json:"insecure,omitempty"`
}
