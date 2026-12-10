package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")

//go:uintptrescapes
func call(name string, args ...uintptr) uintptr {
	result, _, _ := user.NewProc(name).Call(args...)
	return result
}

func wide(s string) *uint16 {
	result, _ := syscall.UTF16PtrFromString(s)
	return result
}

func find(class string) uintptr {
	return call("FindWindowW", uintptr(unsafe.Pointer(wide(class))), 0)
}

func waitFor(class string) uintptr {
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); {
		if h := find(class); h != 0 {
			return h
		}
		time.Sleep(150 * time.Millisecond)
	}
	panic("window not found: " + class)
}

func main() {
	switch os.Args[1] {
	case "pair":
		main := waitFor("AlphaMachiningPCMain")
		edit := call("GetDlgItem", main, 302)
		if edit == 0 {
			panic("code control missing")
		}
		call("SendMessageW", edit, 0x000C, 0, uintptr(unsafe.Pointer(wide(os.Args[2]))))
		button := call("GetDlgItem", main, 301)
		if button == 0 {
			panic("connect button missing")
		}
		call("SendMessageW", button, 0x00F5, 0, 0)
	case "status":
		main := waitFor("AlphaMachiningPCMain")
		status := call("GetDlgItem", main, 111)
		for deadline := time.Now().Add(20 * time.Second); ; {
			var buf [128]uint16
			call("GetWindowTextW", status, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if got := syscall.UTF16ToString(buf[:]); got == os.Args[2] && call("IsWindowVisible", main) != 0 {
				break
			}
			if !time.Now().Before(deadline) {
				panic("expected visible connection result")
			}
			time.Sleep(150 * time.Millisecond)
		}
	case "popup":
		waitFor("AlphaMachiningPCPopup")
		waitFor("AlphaMachiningPCUnread")
	case "badge":
		h := waitFor("AlphaMachiningPCUnread")
		for deadline := time.Now().Add(20 * time.Second); ; {
			var buf [64]uint16
			call("GetWindowTextW", h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if got := syscall.UTF16ToString(buf[:]); got == "안 읽음 "+os.Args[2] {
				break
			}
			if !time.Now().Before(deadline) {
				panic("unexpected unread count")
			}
			time.Sleep(150 * time.Millisecond)
		}
	case "confirm":
		popup := waitFor("AlphaMachiningPCPopup")
		var r struct{ left, top, right, bottom int32 }
		call("GetClientRect", popup, uintptr(unsafe.Pointer(&r)))
		x, y := r.right-80, r.bottom-35
		call("PostMessageW", popup, 0x0202, 0, uintptr(uint32(y)<<16|uint32(x)))
	case "confirm-all":
		badge := waitFor("AlphaMachiningPCUnread")
		var r struct{ left, top, right, bottom int32 }
		call("GetClientRect", badge, uintptr(unsafe.Pointer(&r)))
		x, y := r.right-30, r.bottom/2
		call("PostMessageW", badge, 0x0202, 0, uintptr(uint32(y)<<16|uint32(x)))
		for deadline := time.Now().Add(20 * time.Second); find("AlphaMachiningPCUnread") != 0 || find("AlphaMachiningPCPopup") != 0; {
			if !time.Now().Before(deadline) {
				panic("unread badge or popup remained after confirm-all")
			}
			time.Sleep(150 * time.Millisecond)
		}
	case "stop":
		if main := find("AlphaMachiningPCMain"); main != 0 {
			call("SendMessageW", main, 0x8002, 0, 0)
		}
	default:
		panic("unknown probe action")
	}
	fmt.Println("PASS: " + os.Args[1])
}
