package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "send", "s":
		if len(os.Args) < 3 {
			fmt.Println("错误: 请指定要发送的文件或文件夹路径")
			fmt.Println("用法: fastdrop send <文件或目录路径>")
			os.Exit(1)
		}
		if err := runSend(os.Args[2]); err != nil {
			fmt.Fprintf(os.Stderr, "发送失败: %v\n", err)
			os.Exit(1)
		}
	case "receive", "r":
		saveDir := "."
		if len(os.Args) >= 3 {
			saveDir = os.Args[2]
		}
		if err := runReceive(saveDir); err != nil {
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
	fmt.Println("  fastdrop send <文件/目录>    生成二维码和链接发送文件")
	fmt.Println("  fastdrop receive [保存目录]  启动网页接收端（默认当前目录）")
}
