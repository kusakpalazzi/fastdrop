package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/kusakpalazzi/fastdrop/core"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"rsc.io/qr"
)

type App struct {
	ctx       context.Context
	mu        sync.Mutex
	activeSrv *http.Server
}

type ServiceInfo struct {
	URL      string `json:"url"`
	QRBase64 string `json:"qrBase64"`
	Target   string `json:"target"`
}

type FileItemInfo struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Size  string `json:"size"`
	IsDir bool   `json:"isDir"`
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) StopService() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.activeSrv != nil {
		_ = a.activeSrv.Close()
		a.activeSrv = nil
	}
}

// 支持系统文件框一次多选多个文件
// SelectFiles 打开原生多选文件对话框（兼容 macOS 任意格式及无后缀文件）
func (a *App) SelectFiles() ([]core.SendItem, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "选择要发送的文件",
		CanCreateDirectories: false,
		ShowHiddenFiles:      true, // 允许在 macOS 对话框中选择 .env / .gitignore 等点开头文件
		// 关键：在 macOS 下不要设置 Filters（包括 *.*），留空才能同时支持任意后缀与无后缀文件
	})
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, nil
	}

	var items []core.SendItem
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		items = append(items, core.SendItem{
			Name:  info.Name(),
			Path:  p,
			Size:  info.Size(),
			IsDir: info.IsDir(),
		})
	}
	return items, nil
}

func (a *App) SelectDirectory(title string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
	})
}

// 获取文件/文件夹元信息用于桌面列表展示
func (a *App) InspectPaths(paths []string) []FileItemInfo {
	var result []FileItemInfo
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		sizeStr := core.FormatBytes(info.Size())
		if info.IsDir() {
			sizeStr = "文件夹"
		}
		result = append(result, FileItemInfo{
			Path:  p,
			Name:  filepath.Base(p),
			Size:  sizeStr,
			IsDir: info.IsDir(),
		})
	}
	return result
}

func generateQRBase64(content string) (string, error) {
	code, err := qr.Encode(content, qr.L)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	buf.Write(code.PNG())
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// 接收多个文件/文件夹路径并启动发送服务
func (a *App) StartSend(targetPaths []string) (*ServiceInfo, error) {
	a.StopService()

	if len(targetPaths) == 0 {
		return nil, fmt.Errorf("请至少添加一个要发送的文件或文件夹")
	}

	ip, err := core.GetLocalIP()
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}

	port := listener.Addr().(*net.TCPAddr).Port
	token := core.GenerateToken(4)
	pageURL := fmt.Sprintf("http://%s:%d/%s", ip, port, token)

	mux, err := core.BuildMultiSendMux(token, targetPaths, func(status string) {
		runtime.EventsEmit(a.ctx, "transfer-log", status)
	})
	if err != nil {
		_ = listener.Close()
		return nil, err
	}

	srv := &http.Server{Handler: mux}
	a.mu.Lock()
	a.activeSrv = srv
	a.mu.Unlock()

	go func() {
		_ = srv.Serve(listener)
	}()

	qrImg, err := generateQRBase64(pageURL)
	if err != nil {
		return nil, err
	}

	return &ServiceInfo{
		URL:      pageURL,
		QRBase64: qrImg,
		Target:   fmt.Sprintf("共 %d 个项目", len(targetPaths)),
	}, nil
}

func (a *App) StartReceive(saveDir string) (*ServiceInfo, error) {
	a.StopService()

	if saveDir == "" {
		home, _ := os.UserHomeDir()
		saveDir = filepath.Join(home, "Downloads")
	}
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return nil, err
	}

	ip, err := core.GetLocalIP()
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}

	port := listener.Addr().(*net.TCPAddr).Port
	token := core.GenerateToken(4)
	basePath := "/" + token
	receiveURL := fmt.Sprintf("http://%s:%d%s", ip, port, basePath)

	mux := core.BuildReceiveMux(basePath, saveDir, func(status string) {
		runtime.EventsEmit(a.ctx, "transfer-log", status)
	})

	srv := &http.Server{Handler: mux}
	a.mu.Lock()
	a.activeSrv = srv
	a.mu.Unlock()

	go func() {
		_ = srv.Serve(listener)
	}()

	qrImg, err := generateQRBase64(receiveURL)
	if err != nil {
		return nil, err
	}

	return &ServiceInfo{
		URL:      receiveURL,
		QRBase64: qrImg,
		Target:   saveDir,
	}, nil
}
