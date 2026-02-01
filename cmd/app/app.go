package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"gostify/internal/parser"
)

var (
	version   string
	buildTime string
)

func main() {
	// 定义命令行参数
	var (
		showVersion bool
		serviceName string
		servicePort int
	)

	flag.BoolVar(&showVersion, "version", false, "显示版本信息")
	flag.StringVar(&serviceName, "name", "gost-service", "GOST 服务名称")
	flag.IntVar(&servicePort, "port", 8080, "GOST 服务监听端口")

	flag.Usage = usage
	flag.Parse()

	// 显示版本信息
	if showVersion {
		fmt.Printf("Gostify v%s (构建时间: %s)\n", version, buildTime)
		return
	}

	// 获取位置参数
	args := flag.Args()
	if len(args) < 2 {
		flag.Usage()
		os.Exit(1)
	}

	inputFile := args[0]
	outputFile := args[1]

	// 验证输入文件存在
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		log.Fatalf("错误：输入文件不存在: %s", inputFile)
	}

	// 加载 sing-box 配置
	fmt.Printf("正在加载 sing-box 配置: %s\n", inputFile)
	singBoxConfig, err := parser.LoadSingBoxConfig(inputFile)
	if err != nil {
		log.Fatalf("错误：加载 sing-box 配置失败: %v", err)
	}

	// 验证配置
	if err := singBoxConfig.Validate(); err != nil {
		log.Fatalf("错误：sing-box 配置验证失败: %v", err)
	}

	// 提取 Shadowsocks 出站
	ssOutbounds := singBoxConfig.GetShadowsocksOutbounds()
	if len(ssOutbounds) == 0 {
		log.Fatal("错误：配置文件中没有找到 Shadowsocks 类型的出站")
	}

	fmt.Printf("找到 %d 个 Shadowsocks 出站\n", len(ssOutbounds))

	// 转换为 GOST 配置
	fmt.Println("正在转换为 GOST 配置...")
	gostConfig, err := parser.ConvertSingBoxToGOST(singBoxConfig, serviceName, servicePort)
	if err != nil {
		log.Fatalf("错误：转换失败: %v", err)
	}

	// 确保输出目录存在
	outputDir := filepath.Dir(outputFile)
	if outputDir != "" && outputDir != "." {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			log.Fatalf("错误：创建输出目录失败: %v", err)
		}
	}

	// 保存 GOST 配置
	fmt.Printf("正在保存 GOST 配置到: %s\n", outputFile)
	if err := gostConfig.SaveToFile(outputFile); err != nil {
		log.Fatalf("错误：保存配置文件失败: %v", err)
	}

	// 输出转换结果统计
	fmt.Println()
	fmt.Println("=== 转换完成 ===")
	fmt.Printf("输入文件: %s\n", inputFile)
	fmt.Printf("输出文件: %s\n", outputFile)
	fmt.Printf("服务名称: %s\n", serviceName)
	fmt.Printf("监听端口: %d\n", servicePort)
	fmt.Printf("节点数量: %d\n", gostConfig.CountNodes())
	fmt.Printf("代理链数量: %d\n", len(gostConfig.Chains))
	fmt.Printf("服务数量: %d\n", len(gostConfig.Services))
}

// usage 显示使用帮助
func usage() {
	fmt.Fprintf(os.Stderr, "Gostify - sing-box 到 GOST 配置转换工具\n\n")
	fmt.Fprintf(os.Stderr, "用法: gostify [选项] <singbox配置文件> <gost输出文件>\n\n")
	fmt.Fprintf(os.Stderr, "参数:\n")
	fmt.Fprintf(os.Stderr, "  singbox配置文件    sing-box JSON 配置文件路径\n")
	fmt.Fprintf(os.Stderr, "  gost输出文件       输出的 GOST YAML 配置文件路径\n\n")
	fmt.Fprintf(os.Stderr, "选项:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\n示例:\n")
	fmt.Fprintf(os.Stderr, "  gostify config/singbox.json config/gost.yaml\n")
	fmt.Fprintf(os.Stderr, "  gostify -name my-service -port 9090 config/singbox.json config/gost.yaml\n")
}

func init() {
	// 设置日志格式
	log.SetFlags(0)
}
