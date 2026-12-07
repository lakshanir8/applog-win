//go:build windows

package applog

import (
	"syscall"
	"unsafe"
)

var (
	advapi32             = syscall.NewLazyDLL("advapi32.dll")
	procRegisterSource   = advapi32.NewProc("RegisterEventSourceW")
	procReportEvent      = advapi32.NewProc("ReportEventW")
	procDeregisterSource = advapi32.NewProc("DeregisterEventSource")
)

// report writes one event. Every error is swallowed: logging never breaks the caller.
func report(source string, typ, category uint16, id uint32, text string) {
	src, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return
	}
	msg, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	h, _, _ := procRegisterSource.Call(0, uintptr(unsafe.Pointer(src)))
	if h == 0 {
		return
	}
	defer procDeregisterSource.Call(h)
	strs := []*uint16{msg}
	procReportEvent.Call(h, uintptr(typ), uintptr(category), uintptr(id), 0, 1, 0,
		uintptr(unsafe.Pointer(&strs[0])), 0)
}
