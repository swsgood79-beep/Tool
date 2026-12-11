package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"
)

//go:embed receipt-window-windows.ps1
var receiptWindowScript string

type receiptWindowOpener struct {
	sync.Mutex
	lastTitle string
	lastOpen  time.Time
}

func (o *receiptWindowOpener) open(target string, launch func() string) {
	u, err := url.Parse(target)
	if err != nil || u.Host == "" || u.Path != "/machining-admin" || u.Query().Get("filter") != "receipt" {
		return
	}
	title := "알파 · 입고 확인 | " + u.Host
	o.Lock()
	defer o.Unlock()
	if hwnd := findReceiptWindow(title); hwnd != 0 {
		o.lastOpen = time.Time{}
		if win("IsIconic", hwnd) != 0 {
			win("ShowWindowAsync", hwnd, 9) // SW_RESTORE
		}
		if win("SetForegroundWindow", hwnd) == 0 {
			win("FlashWindow", hwnd, 1)
		}
		return
	}
	// A browser launch can take several seconds before the new tab exposes its title.
	if o.lastTitle == title && time.Since(o.lastOpen) < 5*time.Second {
		return
	}
	o.lastTitle, o.lastOpen = title, time.Now()
	openBrowser(launch())
}

func findReceiptWindow(title string) uintptr {
	for _, suffix := range []string{" - Google Chrome", " - Microsoft Edge", " - Microsoft\u200b Edge", " — Mozilla Firefox"} {
		if hwnd := win("FindWindowW", 0, uintptr(unsafe.Pointer(wide(title+suffix)))); hwnd != 0 {
			return hwnd
		}
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	units := utf16.Encode([]rune(receiptWindowScript))
	encoded := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], unit)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded))
	cmd.Env = append(os.Environ(), "ALPHA_RECEIPT_TAB_TITLE="+title)
	hideChildWindow(cmd)
	result, err := cmd.Output()
	if err != nil {
		return 0
	}
	handle, _ := strconv.ParseUint(strings.TrimSpace(string(result)), 10, strconv.IntSize)
	if handle == 0 || win("IsWindow", uintptr(handle)) == 0 {
		return 0
	}
	return uintptr(handle)
}
