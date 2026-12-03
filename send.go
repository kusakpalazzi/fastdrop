package main

import (
	"archive/zip"
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

//go:embed download.html
var downloadPageHTML string

type downloadPageData struct {
	FileName     string
	FileSize     string
	DownloadHref string
}

func runSend(targetPath string) error {
	info, err := os.Stat(targetPath)
	if err != nil {
		return fmt.Errorf("无法访问路径: %w", err)
	}

	ip, err := getLocalIP()
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	token := generateToken(4)

	isDir := info.IsDir()
	downloadName := filepath.Base(targetPath)
	sizeLabel := formatBytes(info.Size())
	if isDir {
		downloadName += ".zip"
		sizeLabel = "文件夹（下载时自动流式打包为 ZIP）"
	}

	pagePath := "/" + token
	filePathRoute := fmt.Sprintf("/%s/file/%s", token, downloadName)
	pageURL := fmt.Sprintf("http://%s:%d%s", ip, port, pagePath)
	downloadHref := fmt.Sprintf("/%s/file/%s", token, url.PathEscape(downloadName))

	tmpl := template.Must(template.New("download").Parse(downloadPageHTML))

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}

	// 1. 扫码访问的中转网页
	mux.HandleFunc(pagePath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != pagePath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = tmpl.Execute(w, downloadPageData{
			FileName:     downloadName,
			FileSize:     sizeLabel,
			DownloadHref: downloadHref,
		})
	})

	// 2. 点击“立即下载文件”后的真实文件流接口
	mux.HandleFunc(filePathRoute, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, downloadName))

		if isDir {
			w.Header().Set("Content-Type", "application/zip")
			if r.Method == http.MethodHead {
				return
			}
			fmt.Printf("\n[+] 设备 %s 开始下载打包目录...\n", r.RemoteAddr)
			if err := streamZipDirectory(w, targetPath); err != nil {
				fmt.Printf("\n[!] 传输中断: %v\n", err)
				return
			}
		} else {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
			if r.Method == http.MethodHead {
				return
			}
			fmt.Printf("\n[+] 设备 %s 开始下载文件...\n", r.RemoteAddr)
			if err := streamSingleFile(w, targetPath, info.Size()); err != nil {
				fmt.Printf("\n[!] 传输中断: %v\n", err)
				return
			}
		}

		fmt.Println("[✓] 本次传输完成！（如需结束请按 Ctrl+C）")
	})

	fmt.Printf("准备发送: %s\n", targetPath)
	fmt.Printf("下载页面: %s\n", pageURL)
	fmt.Println("请使用手机或同局域网设备扫描下方二维码（按 Ctrl+C 退出）：")
	printQRCode(pageURL)

	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func streamSingleFile(w io.Writer, filePath string, size int64) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	pr := NewProgressReader(f, size, "发送进度")
	_, err = io.Copy(w, pr)
	return err
}

func streamZipDirectory(w io.Writer, dirPath string) error {
	zw := zip.NewWriter(w)
	defer zw.Close()

	pr := &ProgressReader{
		Total:     -1,
		StartTime: time.Now(),
		LastPrint: time.Now(),
		Label:     "打包发送",
	}

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		relPath, err := filepath.Rel(dirPath, path)
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(relPath)
		header.Method = zip.Deflate

		writer, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		pr.Reader = file
		_, err = io.Copy(writer, pr)
		return err
	})

	fmt.Println()
	return err
}
