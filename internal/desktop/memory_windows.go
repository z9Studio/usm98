//go:build windows

package desktop

import (
	"syscall"
	"unsafe"
)

// Win32 helpers ported from kora-os (tray_windows.go / clipboard_paste_windows.go).
var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	psapi    = syscall.NewLazyDLL("psapi.dll")

	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procMonitorFromPoint         = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procIsIconic                 = user32.NewProc("IsIconic")
	procShowWindow               = user32.NewProc("ShowWindow")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procSetFocus                 = user32.NewProc("SetFocus")
	procGetCurrentThreadID       = kernel32.NewProc("GetCurrentThreadId")
	procGetCurrentProcess        = kernel32.NewProc("GetCurrentProcess")
	procEmptyWorkingSet          = psapi.NewProc("EmptyWorkingSet")
)

const (
	hwndTopMost             = ^uintptr(0) // HWND_TOPMOST = (HWND)-1
	swpNoSize               = 0x0001
	swpNoMove               = 0x0002
	swpNoActivate           = 0x0010
	swpShowWindow           = 0x0040
	monitorDefaultToNearest = 0x00000002
	swRestore               = 9
)

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }
type winMonitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

// WebView2 frees its renderer when the window closes; trimming the working
// set returns the process's now-idle pages to the OS.
func purgeWebViewCaches(unsafe.Pointer) {}
func killWebContent(unsafe.Pointer)     {}
func relieveMallocPressure() {
	if proc, _, _ := procGetCurrentProcess.Call(); proc != 0 {
		procEmptyWorkingSet.Call(proc) //nolint:errcheck // best-effort trim
	}
}

// KeepPanelOnDeactivate is macOS-only (NSPanel behaviour).
func KeepPanelOnDeactivate(unsafe.Pointer) {}

// activeWorkArea returns the work area of the monitor under the mouse.
func activeWorkArea() (winRect, bool) {
	var pt winPoint
	if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return winRect{}, false
	}
	packed := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
	monitor, _, _ := procMonitorFromPoint.Call(packed, monitorDefaultToNearest)
	if monitor == 0 {
		return winRect{}, false
	}
	mi := winMonitorInfo{CbSize: uint32(unsafe.Sizeof(winMonitorInfo{}))}
	if r, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return winRect{}, false
	}
	return mi.RcWork, true
}

// PlaceTopCentre moves the window (keeping the size Wails gave it) to the top
// centre of the monitor under the mouse. Coordinates are physical pixels, so
// the top offset is scaled by the window's DPI.
func PlaceTopCentre(nativeWindow unsafe.Pointer, _, _ int, top int) bool {
	hwnd := uintptr(nativeWindow)
	if hwnd == 0 {
		return false
	}
	work, ok := activeWorkArea()
	if !ok {
		return false
	}
	var rect winRect
	if r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); r == 0 {
		return false
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		dpi = 96
	}
	width := rect.Right - rect.Left
	x := work.Left + (work.Right-work.Left-width)/2
	y := work.Top + int32(top)*int32(dpi)/96
	procSetWindowPos.Call(hwnd, hwndTopMost, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate) //nolint:errcheck
	return true
}

// BringToFront raises and focuses a window even when another app is in the
// foreground (Windows otherwise only flashes the taskbar button).
func BringToFront(nativeWindow unsafe.Pointer) {
	hwnd := uintptr(nativeWindow)
	if hwnd == 0 {
		return
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore) //nolint:errcheck
	}
	foreground, _, _ := procGetForegroundWindow.Call()
	fgThread, _, _ := procGetWindowThreadProcessID.Call(foreground, 0)
	ourThread, _, _ := procGetCurrentThreadID.Call()
	attached := false
	if fgThread != 0 && ourThread != 0 && fgThread != ourThread {
		r, _, _ := procAttachThreadInput.Call(ourThread, fgThread, 1)
		attached = r != 0
	}
	keepOnTop(hwnd)
	procBringWindowToTop.Call(hwnd)    //nolint:errcheck
	procSetForegroundWindow.Call(hwnd) //nolint:errcheck
	procSetFocus.Call(hwnd)            //nolint:errcheck
	if attached {
		procAttachThreadInput.Call(ourThread, fgThread, 0) //nolint:errcheck
	}
}

// keepOnTop re-asserts TOPMOST for the floating panel when shown.
func keepOnTop(hwnd uintptr) {
	procSetWindowPos.Call(hwnd, hwndTopMost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow|swpNoActivate) //nolint:errcheck
}
