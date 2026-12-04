# FastDrop

轻量级跨平台局域网文件快传工具，基于 Go 语言构建。支持在桌面端（Windows / macOS / Linux）与移动端（Android）之间免数据线、免云端中转高速互传文件，对方设备无需安装客户端，直接通过浏览器扫码即可上传或下载。

## 核心特性

* **跨端互通，扫码即传**：发送端开启本地 HTTP 服务并生成二维码，接收端用手机/电脑浏览器扫码即可直接下载；多文件或文件夹自动流式打包为 ZIP 传输，不占额外本地磁盘空间。
* **双向快传模式**：支持「我要发送」与「我要接收」两种模式，接收端生成上传页面二维码，手机扫码即可批量上传照片或文件到目标设备。
* **热点离线直连**：内置局域网与手机个人热点网段（如 `192.168.43.x` / `ap` 接口）自动探测兜底机制，无外部 Wi-Fi 路由器的户外环境下开热点即可极速传输。
* **多端统一内核**：核心 HTTP 传输、流式打包与网页端交互代码抽离为独立的 `core` 共享包，桌面端与安卓端共享同一套传输协议。

## 项目结构

本仓库采用 Go Workspace (`go.work`) 管理多模块：

``text
fastdrop/
├── go.work                # Go 多模块工作区配置
├── core/                  # 共享传输内核（HTTP 服务、多文件打包、热点 IP 探测、嵌入式网页模板）
├── fastdrop-gui/          # 桌面端 GUI 应用（基于 Wails v2）
└── fastdrop-android/      # Android 移动端应用（基于 Fyne v2）
``

## 本地构建指南

### 1. 环境准备
* **Go**: 1.21 或更高版本
* **桌面端构建依赖**: [Wails CLI v2](https://wails.io/) (`go install [github.com/wailsapp/wails/v2/cmd/wails@latest](https://github.com/wailsapp/wails/v2/cmd/wails@latest)`)
* **安卓端构建依赖**: JDK 17、Android SDK / NDK，以及 [Fyne CLI](https://fyne.io/) (`go install fyne.io/tools/cmd/fyne@latest`)

### 2. 同步工作区依赖
``bash
go work sync
``

### 3. 编译桌面端 (`fastdrop-gui`)
``bash
cd fastdrop-gui
wails build -clean
# 编译产物输出至 fastdrop-gui/build/bin/fastdrop-gui.exe
``

### 4. 打包安卓端 (`fastdrop-android`)
确保已配置 `ANDROID_HOME` 与 `ANDROID_NDK_HOME` 环境变量：
``bash
cd fastdrop-android
fyne package --target android/arm64 --app-id com.fastdrop.app --icon icon.png
# 打包产物输出至 fastdrop-android/FastDrop.apk
``

## 开源协议

本项目基于 [LICENSE](./LICENSE) 协议开源。