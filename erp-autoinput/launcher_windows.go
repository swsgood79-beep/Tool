package main

import (
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

func main() {
	self, _ := os.Executable()
	dir := filepath.Dir(self)
	run := func(r release) error {
		cmd := exec.Command(filepath.Join(dir, "runtime", "pythonw.exe"), "-E", "-s", "-B", r.file)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "ERP_UPDATE_LAUNCHER=1")
		return cmd.Run()
	}
	manual := len(os.Args) > 1 && os.Args[1] == "--check-update"
	base := release{bundled, filepath.Join(dir, "erp_auto_input.py")}
	active := base
	var u updater
	if local, err := os.UserCacheDir(); err == nil {
		public, _ := hex.DecodeString(releaseKey)
		u = updater{filepath.Join(local, "ERP_AutoInput", "updates-v1"), public, fetchRelease}
		if manual {
			if len(os.Args) != 3 {
				os.Exit(11)
			}
			running, err := strconv.Atoi(os.Args[2])
			if err != nil {
				os.Exit(11)
			}
			os.Exit(u.withAlternateSource(fetchViaGitHubAPI).manual(base, running))
		}
		active = u.start(base, 700*time.Millisecond)
	}
	if manual {
		os.Exit(11)
	}
	if err := run(active); err == nil {
		return
	} else if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 42 {
		// The user explicitly requested a restart after a verified update.
		cmd := exec.Command(self)
		cmd.Dir = dir
		if cmd.Start() == nil {
			return
		}
		if run(active) == nil {
			return
		}
	}
	if active.version > bundled {
		// Do not repeatedly launch a release that failed on this computer.
		n := strconv.Itoa(active.version)
		os.WriteFile(filepath.Join(u.cache, ".failed-"+n), []byte(n), 0600)
		if run(u.latest(base)) == nil {
			return
		}
	}
	box := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	msg, _ := syscall.UTF16PtrFromString("실행 파일과 runtime 폴더가 함께 있어야 합니다. ZIP을 쓰기 가능한 폴더에 모두 풀어 주세요. 오류가 계속되면 진단.cmd를 실행하세요.")
	title, _ := syscall.UTF16PtrFromString("검사성적서 입력 도우미")
	box.Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 16)
}
