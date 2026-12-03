package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/mdp/qrterminal/v3"
)

func getLocalIP() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		if strings.Contains(name, "docker") || strings.Contains(name, "veth") ||
			strings.Contains(name, "vmnet") || strings.Contains(name, "vbox") ||
			strings.Contains(name, "wsl") || strings.Contains(name, "tailscale") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
				if ip4 := ipNet.IP.To4(); ip4 != nil {
					return ip4.String(), nil
				}
			}
		}
	}
	return "", fmt.Errorf("未找到可用的局域网 IP 地址，请检查 Wi-Fi 或网线连接")
}

func generateToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func printQRCode(url string) {
	if runtime.GOOS == "windows" {
		qrterminal.GenerateWithConfig(url, qrterminal.Config{
			Level:     qrterminal.L,
			Writer:    os.Stdout,
			BlackChar: qrterminal.BLACK,
			WhiteChar: qrterminal.WHITE,
			QuietZone: 1,
		})
		return
	}
	qrterminal.GenerateHalfBlock(url, qrterminal.L, os.Stdout)
}

type ProgressReader struct {
	Reader    io.Reader
	Total     int64
	Current   int64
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
	n, err := pr.Reader.Read(p)
	if n > 0 {
		pr.Current += int64(n)
		if time.Since(pr.LastPrint) > 100*time.Millisecond || err == io.EOF {
			pr.print()
			pr.LastPrint = time.Now()
		}
	}
	if err == io.EOF {
		pr.print()
		fmt.Println()
	}
	return n, err
}

func (pr *ProgressReader) print() {
	elapsed := time.Since(pr.StartTime).Seconds()
	if elapsed <= 0 {
		elapsed = 0.001
	}
	speed := float64(pr.Current) / elapsed

	if pr.Total > 0 {
		percent := float64(pr.Current) / float64(pr.Total) * 100
		barWidth := 25
		filled := int(percent / 100 * float64(barWidth))
		if filled > barWidth {
			filled = barWidth
		}
		bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
		fmt.Printf("\r%s [%s] %.1f%% (%s / %s) %s/s   ",
			pr.Label, bar, percent, formatBytes(pr.Current), formatBytes(pr.Total), formatBytes(int64(speed)))
	} else {
		fmt.Printf("\r%s 已传输: %s (%s/s)   ",
			pr.Label, formatBytes(pr.Current), formatBytes(int64(speed)))
	}
}

func formatBytes(b int64) string {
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
