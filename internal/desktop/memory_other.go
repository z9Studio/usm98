//go:build !darwin && !windows

package desktop

import "unsafe"

// WebView2 (Windows) and WebKitGTK (Linux) free their renderer when the
// window is closed; Go-side GC in ReleaseMemory is all that is needed.
func purgeWebViewCaches(unsafe.Pointer) {}
func killWebContent(unsafe.Pointer)     {}
func relieveMallocPressure()            {}

// PlaceTopCentre is native only on macOS; callers fall back to screen work areas.
func PlaceTopCentre(unsafe.Pointer, int, int, int) bool { return false }

// KeepPanelOnDeactivate is macOS-only (NSPanel behaviour).
func KeepPanelOnDeactivate(unsafe.Pointer) {}

// BringToFront is a no-op where the window manager already honours focus requests.
func BringToFront(unsafe.Pointer) {}
