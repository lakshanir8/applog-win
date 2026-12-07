//go:build windows

package applog

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	advapi32             = syscall.NewLazyDLL("advapi32.dll")
	procRegisterSource   = advapi32.NewProc("RegisterEventSourceW")
	procReportEvent      = advapi32.NewProc("ReportEventW")
	procDeregisterSource = advapi32.NewProc("DeregisterEventSource")
)

// report writes one event and returns the Windows error, if any. Sinks swallow it: logging never breaks the caller.
func report(source string, typ, category uint16, id uint32, text string) error {
	src, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	msg, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	h, _, e := procRegisterSource.Call(0, uintptr(unsafe.Pointer(src)))
	if h == 0 {
		return fmt.Errorf("RegisterEventSource: %v", e)
	}
	defer procDeregisterSource.Call(h)
	strs := []*uint16{msg}
	r, _, e := procReportEvent.Call(h, uintptr(typ), uintptr(category), uintptr(id), 0, 1, 0,
		uintptr(unsafe.Pointer(&strs[0])), 0)
	if r == 0 {
		return fmt.Errorf("ReportEvent: %v", e)
	}
	return nil
}
