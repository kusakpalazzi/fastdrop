package core

import (
"crypto/rand"
"encoding/hex"
"fmt"
"io"
"net"
"strings"
"time"
)

func GetLocalIP() (string, error) {
if conn, err := net.Dial("udp", "8.8.8.8:80"); err == nil {
defer conn.Close()
if localAddr, ok := conn.LocalAddr().(*net.UDPAddr); ok && !localAddr.IP.IsLoopback() {
return localAddr.IP.String(), nil
}
}

ifaces, err := net.Interfaces()
if err != nil {
return "", err
}

var fallbackIP string
for _, iface := range ifaces {
if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
continue
}
addrs, err := iface.Addrs()
if err != nil {
continue
}
for _, addr := range addrs {
var ip net.IP
switch v := addr.(type) {
case *net.IPNet:
ip = v.IP
case *net.IPAddr:
ip = v.IP
}
if ip == nil || ip.IsLoopback() || ip.To4() == nil {
continue
}
ipStr := ip.String()
if strings.HasPrefix(ipStr, "192.168.43.") || strings.Contains(iface.Name, "ap") {
return ipStr, nil
}
if isPrivateIPv4(ip) && fallbackIP == "" {
fallbackIP = ipStr
}
}
}

if fallbackIP != "" {
return fallbackIP, nil
}
return "", fmt.Errorf("未检测到局域网或热点 IP，请确认已开启热点或连接 Wi-Fi")
}

func isPrivateIPv4(ip net.IP) bool {
ip4 := ip.To4()
if ip4 == nil {
return false
}
return ip4[0] == 10 ||
(ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31) ||
(ip4[0] == 192 && ip4[1] == 168)
}

func GenerateToken(nBytes int) string {
b := make([]byte, nBytes)
_, _ = rand.Read(b)
return hex.EncodeToString(b)
}

func FormatBytes(b int64) string {
const unit = 1024
if b < unit {
return fmt.Sprintf("%d B", b)
}
div, exp := int64(unit), 0
for n := b / unit; n >= unit; n /= unit {
div *= unit
exp++
}
return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

type ProgressReader struct {
Reader    io.Reader
Total     int64
StartTime time.Time
LastPrint time.Time
Label     string
}

func NewProgressReader(r io.Reader, total int64, label string) *ProgressReader {
now := time.Now()
return &ProgressReader{
Reader:    r,
Total:     total,
StartTime: now,
LastPrint: now,
Label:     label,
}
}

func (pr *ProgressReader) Read(p []byte) (int, error) {
return pr.Reader.Read(p)
}

func PrintQRCode(url string) {}