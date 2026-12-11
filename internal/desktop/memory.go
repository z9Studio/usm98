package desktop

import (
	"runtime"
	"runtime/debug"
	"time"
	"unsafe"
)

// ReleaseMemory trims caches of the given native window (nil = every window)
// and returns freed Go heap to the OS. Runs asynchronously: callers are often
// on the UI thread, and the webview needs a moment to drop its references.
func ReleaseMemory(nativeWindow unsafe.Pointer) {
	purgeWebViewCaches(nativeWindow)
	go func() {
		time.Sleep(150 * time.Millisecond)
		relieveMallocPressure()
		runtime.GC()
		debug.FreeOSMemory()
	}()
}

// ReleaseWebView kills the window's web content process before the window is
// closed, so its memory is returned immediately rather than lingering.
func ReleaseWebView(nativeWindow unsafe.Pointer) {
	if nativeWindow != nil {
		killWebContent(nativeWindow)
	}
}
