package main

import (
	"github.com/kusakpalazzi/fastdrop/core"
"bytes"
"fmt"
"image/png"
"io"
"net"
"net/http"
"os"
"path/filepath"
"sync"

"fyne.io/fyne/v2"
"fyne.io/fyne/v2/app"
"fyne.io/fyne/v2/canvas"
"fyne.io/fyne/v2/container"
"fyne.io/fyne/v2/dialog"
"fyne.io/fyne/v2/widget"
"rsc.io/qr"
)

type MobileServer struct {
mu        sync.Mutex
activeSrv *http.Server
}

func (m *MobileServer) Stop() {
m.mu.Lock()
defer m.mu.Unlock()
if m.activeSrv != nil {
_ = m.activeSrv.Close()
m.activeSrv = nil
}
}

func (m *MobileServer) Start(mux http.Handler) (string, error) {
m.Stop()

ip, err := core.GetLocalIP()
if err != nil {
return "", err
}
listener, err := net.Listen("tcp", ":0")
if err != nil {
return "", err
}
port := listener.Addr().(*net.TCPAddr).Port
url := fmt.Sprintf("http://%s:%d", ip, port)

srv := &http.Server{Handler: mux}
m.mu.Lock()
m.activeSrv = srv
m.mu.Unlock()

go func() {
_ = srv.Serve(listener)
}()

return url, nil
}

func makeQRImage(content string) (*canvas.Image, error) {
code, err := qr.Encode(content, qr.L)
if err != nil {
return nil, err
}
img, err := png.Decode(bytes.NewReader(code.PNG()))
if err != nil {
return nil, err
}
qrCanvas := canvas.NewImageFromImage(img)
qrCanvas.FillMode = canvas.ImageFillContain
qrCanvas.SetMinSize(fyne.NewSize(240, 240))
return qrCanvas, nil
}

func main() {
myApp := app.NewWithID("com.fastdrop.mobile")
win := myApp.NewWindow("FastDrop 手机快传")
srv := &MobileServer{}

qrHolder := container.NewCenter()
urlLabel := widget.NewLabel("请先开启热点或连接同一 Wi-Fi")
urlLabel.Wrapping = fyne.TextWrapBreak
logLabel := widget.NewLabel("等待操作...")
logLabel.Wrapping = fyne.TextWrapWord

updateLog := func(msg string) {
fyne.Do(func() {
logLabel.SetText(msg)
})
}

showQR := func(fullURL, tip string) {
qrImg, err := makeQRImage(fullURL)
if err != nil {
updateLog("生成二维码失败: " + err.Error())
return
}
qrHolder.Objects = []fyne.CanvasObject{qrImg}
qrHolder.Refresh()
urlLabel.SetText(fullURL)
updateLog(tip)
}

var cachedPaths []string
sendListLabel := widget.NewLabel("尚未添加文件")
sendListLabel.Wrapping = fyne.TextWrapWord

refreshSendList := func() {
if len(cachedPaths) == 0 {
sendListLabel.SetText("尚未添加文件")
return
}
text := fmt.Sprintf("已添加 %d 个文件：\n", len(cachedPaths))
for i, p := range cachedPaths {
text += fmt.Sprintf("%d. %s\n", i+1, filepath.Base(p))
}
sendListLabel.SetText(text)
}

addFileBtn := widget.NewButton("+ 添加要发送的文件", func() {
dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
if err != nil {
updateLog("选择失败: " + err.Error())
return
}
if reader == nil {
return
}
defer reader.Close()

cacheDir := filepath.Join(os.TempDir(), "fastdrop_send")
_ = os.MkdirAll(cacheDir, 0755)
localPath := filepath.Join(cacheDir, reader.URI().Name())

out, err := os.Create(localPath)
if err != nil {
updateLog("缓存文件失败: " + err.Error())
return
}
_, copyErr := io.Copy(out, reader)
out.Close()
if copyErr != nil {
updateLog("读取文件失败: " + copyErr.Error())
return
}

exists := false
for _, p := range cachedPaths {
if p == localPath {
exists = true
break
}
}
if !exists {
cachedPaths = append(cachedPaths, localPath)
}
refreshSendList()
updateLog("已添加: " + reader.URI().Name())
}, win)
})

clearBtn := widget.NewButton("清空列表", func() {
cachedPaths = nil
srv.Stop()
qrHolder.Objects = nil
qrHolder.Refresh()
urlLabel.SetText("")
refreshSendList()
updateLog("已清空发送列表")
})

startSendBtn := widget.NewButton("生成发送二维码", func() {
if len(cachedPaths) == 0 {
updateLog("请先点击上方按钮添加文件")
return
}
token := core.GenerateToken(4)
mux, err := core.BuildMultiSendMux(token, cachedPaths, func(status string) {
updateLog(status)
})
if err != nil {
updateLog("启动失败: " + err.Error())
return
}
baseURL, err := srv.Start(mux)
if err != nil {
updateLog("网络错误: " + err.Error())
return
}
showQR(baseURL+"/"+token, "对方手机扫码即可下载文件")
})

sendTab := container.NewVBox(
container.NewGridWithColumns(2, addFileBtn, clearBtn),
sendListLabel,
startSendBtn,
)

startRecvBtn := widget.NewButton("开启接收服务（保存至 Download/FastDrop）", func() {
saveDir := "/storage/emulated/0/Download/FastDrop"
if err := os.MkdirAll(saveDir, 0755); err != nil {
saveDir = filepath.Join(os.TempDir(), "FastDropRecv")
_ = os.MkdirAll(saveDir, 0755)
}
token := core.GenerateToken(4)
basePath := "/" + token
mux := core.BuildReceiveMux(basePath, saveDir, func(status string) {
updateLog(status)
})
baseURL, err := srv.Start(mux)
if err != nil {
updateLog("启动接收失败: " + err.Error())
return
}
showQR(baseURL+basePath, "对方手机扫码即可上传文件，保存至: "+saveDir)
})

recvTab := container.NewVBox(
widget.NewLabel("接收的文件将直接保存在系统下载目录中："),
startRecvBtn,
)

tabs := container.NewAppTabs(
container.NewTabItem("发送文件", sendTab),
container.NewTabItem("接收文件", recvTab),
)
tabs.OnSelected = func(_ *container.TabItem) {
srv.Stop()
qrHolder.Objects = nil
qrHolder.Refresh()
urlLabel.SetText("")
}

content := container.NewVScroll(container.NewVBox(
tabs,
widget.NewSeparator(),
qrHolder,
urlLabel,
widget.NewSeparator(),
logLabel,
))

win.SetContent(content)
win.SetOnClosed(func() {
srv.Stop()
})
win.ShowAndRun()
}