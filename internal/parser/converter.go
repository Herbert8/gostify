package parser

import "fmt"

// singbox2gost 将 sing-box 出站配置转换为 GOST 节点配置
// 用于将 Shadowsocks 类型的 sing-box 出站转换为 GOST 可用的节点格式
func singbox2gost(singBoxOutbound Outbound) GOSTNode {
	var gostNode GOSTNode

	gostNode.Name = singBoxOutbound.Tag
	gostNode.Addr = fmt.Sprintf("%s:%d", singBoxOutbound.Server, singBoxOutbound.ServerPort)

	gostNode.Connector.Type = "ss"
	gostNode.Connector.Auth = &GOSTAuthConfig{
		Username: singBoxOutbound.Method,
		Password: singBoxOutbound.Password,
	}

	gostNode.Dialer.Type = "tcp"

	return gostNode
}

// makeDefaultGOSTService 创建默认的 GOST 服务配置
// name: 服务名称
// port: 监听端口
// chainName: 关联的代理链名称
func makeDefaultGOSTService(name string, port int, chainName string) GOSTService {
	var gostService GOSTService
	gostService.Name = name
	gostService.Addr = fmt.Sprintf(":%d", port)
	gostService.Handler.Type = "auto"
	gostService.Handler.Chain = chainName
	gostService.Listener.Type = "tcp"
	return gostService
}

// makeDefaultGOSTChain 创建包含单个跳的默认 GOST 代理链配置
// chainName: 代理链名称
// gostNodeList: 节点列表，将被添加到代理链的单个跳中
func makeDefaultGOSTChain(chainName string, gostNodeList []GOSTNode) GOSTChain {
	var gostChain GOSTChain
	var gostHop GOSTHop
	gostHop.Name = "DefaultHop"
	gostHop.Nodes = gostNodeList

	gostChain.Name = chainName
	gostChain.Hops = []GOSTHop{gostHop}

	return gostChain
}

// singboxNodeList2GOSTNodeList 将 sing-box 出站列表转换为 GOST 节点列表
// port: 监听端口（当前未使用，保留供未来扩展）
// singBoxOutbounds: sing-box 出站配置列表
// 返回转换后的 GOST 节点列表
func singboxNodeList2GOSTNodeList(port int, singBoxOutbounds []Outbound) []GOSTNode {
	var gostNdoeList []GOSTNode
	for _, outbound := range singBoxOutbounds {
		gostNode := singbox2gost(outbound)
		gostNdoeList = append(gostNdoeList, gostNode)
	}
	return gostNdoeList
}

// ConvertSingBoxToGOST 将 sing-box 配置转换为 GOST 配置
// singBoxConfig: sing-box 配置
// serviceName: GOST 服务名称
// port: GOST 服务监听端口
// 返回转换后的 GOST 配置
func ConvertSingBoxToGOST(singBoxConfig *SingBoxConfig, serviceName string, port int) (*GOSTConfig, error) {
	// 提取所有 Shadowsocks 类型的出站
	ssOutbounds := singBoxConfig.GetShadowsocksOutbounds()

	if len(ssOutbounds) == 0 {
		return nil, fmt.Errorf("未找到任何 Shadowsocks 类型的出站配置")
	}

	// 转换为 GOST 节点列表
	gostNodes := singboxNodeList2GOSTNodeList(port, ssOutbounds)

	// 创建代理链名称
	chainName := "proxy-chain"

	// 创建默认的 GOST 服务和代理链
	gostService := makeDefaultGOSTService(serviceName, port, chainName)
	gostChain := makeDefaultGOSTChain(chainName, gostNodes)

	// 创建完整的 GOST 配置
	var gostConfig GOSTConfig
	gostConfig.Services = []GOSTService{gostService}
	gostConfig.Chains = []GOSTChain{gostChain}

	return &gostConfig, nil
}
