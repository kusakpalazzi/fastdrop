package main

import (
"context"
"embed"
"os"

"github.com/wailsapp/wails/v2"
"github.com/wailsapp/wails/v2/pkg/options"
"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

func main() {
// 如果命令行带了 send / receive 参数，保持原有纯 CLI 行为
if len(os.Args) >= 2 {
runCLI()
return
}

// 无参数双击启动时，打开原生桌面 GUI 窗口
app := NewApp()
err := wails.Run(&options.App{
Title:     "FastDrop 局域网快传",
Width:     460,
Height:    640,
MinWidth:  420,
MinHeight: 580,
AssetServer: &assetserver.Options{
Assets: assets,
},
OnStartup: app.startup,
OnShutdown: func(_ context.Context) {
app.StopService()
},
Bind: []interface{}{
app,
},
})
if err != nil {
println("Error:", err.Error())
}
}