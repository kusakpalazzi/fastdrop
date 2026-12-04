package main

import (
	"github.com/kusakpalazzi/fastdrop/core"
	"fmt"
	"os"
)

func runCLI() {
	cmd := os.Args[1]
	switch cmd {
	case "send", "s":
		if len(os.Args) < 3 {
			fmt.Println("错误: 请指定要发送的文件或文件夹路径")
			fmt.Println("用法: fastdrop send <文件或目录1> [文件或目录2 ...]")
			os.Exit(1)
		}
		if err := core.RunSend(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "发送失败: %v\n", err)
			os.Exit(1)
		}
	case "receive", "r":
		saveDir := "."
		if len(os.Args) >= 3 {
			saveDir = os.Args[2]
		}
		if err := core.RunReceive(saveDir); err != nil {
			fmt.Fprintf(os.Stderr, "接收失败: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("FastDrop - 跨平台局域网极速快传工具")
	fmt.Println("\n用法:")
	fmt.Println("  直接双击运行                     启动原生桌面 GUI 界面")
	fmt.Println("  fastdrop send <文件/目录...>     生成二维码和链接发送多个文件")
	fmt.Println("  fastdrop receive [保存目录]      启动网页接收端（默认当前目录）")
}
