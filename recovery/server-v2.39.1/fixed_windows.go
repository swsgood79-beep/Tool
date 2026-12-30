package main

import "syscall"

func init() {
	fixedServiceAvailable = func() bool {
		var k syscall.Handle
		if syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, syscall.StringToUTF16Ptr("SYSTEM\\CurrentControlSet\\Services\\Cloudflared"), 0, syscall.KEY_READ, &k) != nil {
			return false
		}
		syscall.RegCloseKey(k)
		return true
	}
}
