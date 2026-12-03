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
	"strings"
	"time"
)

//go:embed download.html
var downloadPageHTML string

type downloadItemView struct {
	Name string
	Size string
	Href string
}

type downloadPageData struct {
	Items      []downloadItemView
	ShowZipAll bool
	ZipAllHref string
}

func buildMultiSendMux(token string, targetPaths []string, onLog func(string)) (*http.ServeMux, error) {
	type targetEntry struct {
		path         string
		downloadName string
		info         os.FileInfo
		isDir        bool
	}

	var entries []targetEntry
	usedNames := make(map[string]int)

	for _, p := range targetPaths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("无法访问路径 %s: %w", p, err)
		}
		isDir := info.IsDir()
		baseName := filepath.Base(p)
		if isDir {
			baseName += ".zip"
		}
		if count, exists := usedNames[baseName]; exists {
			usedNames[baseName] = count + 1
			ext := filepath.Ext(baseName)
			stem := strings.TrimSuffix(baseName, ext)
			baseName = fmt.Sprintf("%s(%d)%s", stem, count, ext)
		} else {
			usedNames[baseName] = 1
		}
		entries = append(entries, targetEntry{
			path:         p,
			downloadName: baseName,
			info:         info,
			isDir:        isDir,
		})
	}

	pagePath := "/" + token
	zipAllRoute := fmt.Sprintf("/%s/zip-all", token)
	tmpl := template.Must(template.New("download").Parse(downloadPageHTML))
	mux := http.NewServeMux()

	var viewItems []downloadItemView
	for i, entry := range entries {
		item := entry
		itemRoute := fmt.Sprintf("/%s/item/%d/%s", token, i, item.downloadName)
		itemHref := fmt.Sprintf("/%s/item/%d/%s", token, i, url.PathEscape(item.downloadName))

		sizeLabel := formatBytes(item.info.Size())
		if item.isDir {
			sizeLabel = "文件夹（自动打包为 ZIP）"
		}
		viewItems = append(viewItems, downloadItemView{
			Name: item.downloadName,
			Size: sizeLabel,
			Href: itemHref,
		})

		mux.HandleFunc(itemRoute, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, item.downloadName))

			if item.isDir {
				w.Header().Set("Content-Type", "application/zip")
				if r.Method == http.MethodHead {
					return
				}
				if onLog != nil {
					onLog(fmt.Sprintf("[+] 设备 %s 开始下载目录: %s", r.RemoteAddr, item.downloadName))
				}
				if err := streamZipTargets(w, []string{item.path}); err != nil {
					if onLog != nil {
						onLog(fmt.Sprintf("[!] 传输中断: %v", err))
					}
					return
				}
			} else {
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Header().Set("Content-Length", strconv.FormatInt(item.info.Size(), 10))
				if r.Method == http.MethodHead {
					return
				}
				if onLog != nil {
					onLog(fmt.Sprintf("[+] 设备 %s 开始下载文件: %s", r.RemoteAddr, item.downloadName))
				}
				if err := streamSingleFile(w, item.path, item.info.Size()); err != nil {
					if onLog != nil {
						onLog(fmt.Sprintf("[!] 传输中断: %v", err))
					}
					return
				}
			}

			if onLog != nil {
				onLog(fmt.Sprintf("[✓] 传输完成: %s", item.downloadName))
			}
		})
	}

	mux.HandleFunc(zipAllRoute, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="fastdrop_files.zip"`)
		w.Header().Set("Content-Type", "application/zip")
		if r.Method == http.MethodHead {
			return
		}
		if onLog != nil {
			onLog(fmt.Sprintf("[+] 设备 %s 开始打包下载全部 %d 个项目...", r.RemoteAddr, len(targetPaths)))
		}
		if err := streamZipTargets(w, targetPaths); err != nil {
			if onLog != nil {
				onLog(fmt.Sprintf("[!] 打包传输中断: %v", err))
			}
			return
		}
		if onLog != nil {
			onLog("[✓] 全部文件打包传输完成！")
		}
	})

	mux.HandleFunc(pagePath, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != pagePath {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = tmpl.Execute(w, downloadPageData{
			Items:      viewItems,
			ShowZipAll: len(viewItems) > 1,
			ZipAllHref: zipAllRoute,
		})
	})

	return mux, nil
}

func runSend(targetPaths []string) error {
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
	pageURL := fmt.Sprintf("http://%s:%d/%s", ip, port, token)

	mux, err := buildMultiSendMux(token, targetPaths, func(msg string) {
		fmt.Println("\n" + msg)
	})
	if err != nil {
		return err
	}

	fmt.Printf("准备发送 %d 个项目:\n", len(targetPaths))
	for _, p := range targetPaths {
		fmt.Printf("  - %s\n", p)
	}
	fmt.Printf("下载页面: %s\n", pageURL)
	fmt.Println("请使用手机或同局域网设备扫描下方二维码（按 Ctrl+C 退出）：")
	printQRCode(pageURL)

	srv := &http.Server{Handler: mux}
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

func streamZipTargets(w io.Writer, paths []string) error {
	zw := zip.NewWriter(w)
	defer zw.Close()

	pr := &ProgressReader{
		Total:     -1,
		StartTime: time.Now(),
		LastPrint: time.Now(),
		Label:     "打包发送",
	}

	for _, rootPath := range paths {
		info, err := os.Stat(rootPath)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			if err := addFileToZip(zw, rootPath, filepath.Base(rootPath), info, pr); err != nil {
				return err
			}
			continue
		}

		rootBase := filepath.Base(rootPath)
		err = filepath.Walk(rootPath, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() {
				return err
			}
			relPath, err := filepath.Rel(rootPath, path)
			if err != nil {
				return err
			}
			zipName := filepath.ToSlash(filepath.Join(rootBase, relPath))
			return addFileToZip(zw, path, zipName, fi, pr)
		})
		if err != nil {
			return err
		}
	}

	fmt.Println()
	return nil
}

func addFileToZip(zw *zip.Writer, diskPath, zipEntryName string, info os.FileInfo, pr *ProgressReader) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = zipEntryName
	header.Method = zip.Deflate

	writer, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}

	file, err := os.Open(diskPath)
	if err != nil {
		return err
	}
	defer file.Close()

	pr.Reader = file
	_, err = io.Copy(writer, pr)
	return err
}
