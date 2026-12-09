package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

const (
	machiningPCPrefix = "/machining-pc/"
	machiningPCTarget = "/machining-admin?filter=receipt"
)

type machiningPCLink struct {
	Origin, AccountID, Secret, PublicKey, Installation string
}

// Authenticated response fields consumed by the shared popup and client.
type TeamNotice struct {
	ID                             int64
	Test                           bool
	TestKind, Order, Project, Part string
	Phase, Worker, Purchase        string
	Quantity, Completed, Required  int
	At                             time.Time
}

var (
	kst          = time.FixedZone("Asia/Seoul", 9*3600)
	validPhotoID = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	tunnelOrigin = regexp.MustCompile(`^https://[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com$`)
)

func validBrowserReconnectOrigin(origin string) bool { return tunnelOrigin.MatchString(origin) }
func machiningPCProof(origin, nonce string) []byte {
	return []byte("alpha-machining-pc-v1\n" + origin + "\n" + nonce)
}
func equal(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) }
func token() string {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(secret[:])
}
func fmtID(id int64) string { return strconv.FormatInt(id, 10) }
func jsonRaw(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

func main() {
	machiningPCShowPairResult = true
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	machiningPCClientHTTP.Transport = transport
	config, err := os.UserConfigDir()
	if err == nil {
		err = runMachiningPC(config)
	}
	if err != nil {
		win("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(err.Error()))), uintptr(unsafe.Pointer(wide(pcAlertTitle))), 0x10)
		os.Exit(1)
	}
}

type blob struct {
	Size uint32
	Data *byte
}

func protect(data []byte) ([]byte, error)   { return crypt(data, "CryptProtectData") }
func unprotect(data []byte) ([]byte, error) { return crypt(data, "CryptUnprotectData") }

func crypt(data []byte, procedure string) ([]byte, error) {
	in := blob{Size: uint32(len(data))}
	if len(data) != 0 {
		in.Data = &data[0]
	}
	var out blob
	r, _, err := syscall.NewLazyDLL("crypt32.dll").NewProc(procedure).Call(
		uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	if r == 0 {
		return nil, fmt.Errorf("Windows DPAPI: %w", err)
	}
	defer kernel32.NewProc("LocalFree").Call(uintptr(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...), nil
}

func atomicFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".connection-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func lockData(path string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return func() { syscall.CloseHandle(h) }, nil
}

func openBrowser(url string) {
	shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
}
