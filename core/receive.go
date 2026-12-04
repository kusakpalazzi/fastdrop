package core

import (
_ "embed"
"fmt"
"io"
"net"
"net/http"
"os"
"path/filepath"
)

//go:embed index.html
var uploadHTML []byte

func BuildReceiveMux(basePath string, saveDir string, onLog func(string)) *http.ServeMux {
mux := http.NewServeMux()

mux.HandleFunc(basePath, func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/html; charset=utf-8")
_, _ = w.Write(uploadHTML)
})

mux.HandleFunc(basePath+"/upload", func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
return
}

reader, err := r.MultipartReader()
if err != nil {
http.Error(w, "无效的上传请求", http.StatusBadRequest)
return
}

for {
part, err := reader.NextPart()
if err == io.EOF {
break
}
if err != nil {
http.Error(w, err.Error(), http.StatusInternalServerError)
return
}
if part.FileName() == "" {
continue
}

safeName := filepath.Base(part.FileName())
destPath := getUniqueFilePath(saveDir, safeName)

outFile, err := os.Create(destPath)
if err != nil {
http.Error(w, "无法创建本地文件", http.StatusInternalServerError)
return
}

if onLog != nil {
onLog(fmt.Sprintf("[+] 正在接收文件: %s", filepath.Base(destPath)))
}
pr := NewProgressReader(part, -1, "接收进度")
_, copyErr := io.Copy(outFile, pr)
outFile.Close()

if copyErr != nil {
if onLog != nil {
onLog(fmt.Sprintf("[!] 写入文件失败: %v", copyErr))
}
http.Error(w, "写入文件失败", http.StatusInternalServerError)
return
}
if onLog != nil {
onLog(fmt.Sprintf("[✓] 已保存至: %s", destPath))
}
}

w.WriteHeader(http.StatusOK)
_, _ = w.Write([]byte("OK"))
})

return mux
}

func RunReceive(saveDir string) error {
if err := os.MkdirAll(saveDir, 0755); err != nil {
return fmt.Errorf("无法创建保存目录: %w", err)
}

ip, err := GetLocalIP()
if err != nil {
return err
}

listener, err := net.Listen("tcp", ":0")
if err != nil {
return err
}
port := listener.Addr().(*net.TCPAddr).Port
token := GenerateToken(4)

basePath := "/" + token
receiveURL := fmt.Sprintf("http://%s:%d%s", ip, port, basePath)

mux := BuildReceiveMux(basePath, saveDir, func(msg string) {
fmt.Println("\n" + msg)
})

absSaveDir, _ := filepath.Abs(saveDir)
fmt.Printf("文件将保存至: %s\n", absSaveDir)
fmt.Printf("上传页面链接: %s\n", receiveURL)
fmt.Println("请使用手机扫描下方二维码发送文件（按 Ctrl+C 退出）：")
PrintQRCode(receiveURL)

return http.Serve(listener, mux)
}

func getUniqueFilePath(dir, filename string) string {
dest := filepath.Join(dir, filename)
if _, err := os.Stat(dest); os.IsNotExist(err) {
return dest
}
ext := filepath.Ext(filename)
name := filename[:len(filename)-len(ext)]
for i := 1; ; i++ {
candidate := filepath.Join(dir, fmt.Sprintf("%s(%d)%s", name, i, ext))
if _, err := os.Stat(candidate); os.IsNotExist(err) {
return candidate
}
}
}
