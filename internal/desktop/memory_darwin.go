//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <malloc/malloc.h>

#pragma clang diagnostic ignored "-Warc-performSelector-leaks"
#pragma clang diagnostic ignored "-Wundeclared-selector"

static WKWebView* findWebView(NSView* view) {
    if ([view isKindOfClass:[WKWebView class]]) return (WKWebView*)view;
    for (NSView *sub in [view subviews]) {
        WKWebView *found = findWebView(sub);
        if (found != nil) return found;
    }
    return nil;
}

static WKWebView* windowWebView(NSWindow* window) {
    if (window == nil || [window contentView] == nil) return nil;
    return findWebView([window contentView]);
}

// Private WebKit selectors are optional: each call is guarded so a future
// macOS that drops one simply skips that step.
static void collectJavaScriptGarbage(WKWebView *wv) {
    WKProcessPool *pool = [[wv configuration] processPool];
    if (pool && [pool respondsToSelector:@selector(_garbageCollectJavaScriptObjects)]) {
        [pool performSelector:@selector(_garbageCollectJavaScriptObjects)];
    }
}

static void purgeWebViewCachesNative(void* windowPtr) {
    dispatch_async(dispatch_get_main_queue(), ^{
        @autoreleasepool {
            [[NSURLCache sharedURLCache] removeAllCachedResponses];
            NSSet *types = [NSSet setWithObjects:WKWebsiteDataTypeMemoryCache, WKWebsiteDataTypeDiskCache, nil];
            [[WKWebsiteDataStore defaultDataStore] removeDataOfTypes:types
                                                       modifiedSince:[NSDate distantPast]
                                                   completionHandler:^{}];
            if (windowPtr != NULL) {
                WKWebView *wv = windowWebView((__bridge NSWindow*)windowPtr);
                if (wv) collectJavaScriptGarbage(wv);
            } else {
                for (NSWindow *w in [NSApp windows]) {
                    WKWebView *wv = windowWebView(w);
                    if (wv) collectJavaScriptGarbage(wv);
                }
            }
        }
    });
}

static void killWebContentNative(void* windowPtr) {
    dispatch_async(dispatch_get_main_queue(), ^{
        @autoreleasepool {
            WKWebView *wv = windowWebView((__bridge NSWindow*)windowPtr);
            if (wv == nil) return;
            [wv setNavigationDelegate:nil];
            [wv setUIDelegate:nil];
            [wv stopLoading];
            if ([wv respondsToSelector:@selector(_killWebContentProcess)]) {
                [wv performSelector:@selector(_killWebContentProcess)];
            }
            if ([wv respondsToSelector:@selector(_close)]) {
                [wv performSelector:@selector(_close)];
            }
        }
    });
}

static void relieveMallocPressureNative(void) {
    malloc_zone_pressure_relief(NULL, 0);
}

// NSPanel defaults to hidesOnDeactivate=YES: AppKit would hide/re-show the
// spotlight panel whenever app activation changes, behind our lifecycle's back.
static void keepPanelOnDeactivateNative(void* windowPtr) {
    void (^apply)(void) = ^{
        NSWindow *window = (__bridge NSWindow*)windowPtr;
        if ([window isKindOfClass:[NSPanel class]]) [(NSPanel *)window setHidesOnDeactivate:NO];
    };
    if ([NSThread isMainThread]) apply(); else dispatch_sync(dispatch_get_main_queue(), apply);
}

// Spotlight-style placement: horizontally centred, `top` points below the
// menu bar of the screen that holds the mouse pointer.
static void placeTopCentreNative(void* windowPtr, int width, int height, int top) {
    void (^place)(void) = ^{
        NSWindow *window = (__bridge NSWindow*)windowPtr;
        NSPoint mouse = [NSEvent mouseLocation];
        NSScreen *screen = [NSScreen mainScreen];
        for (NSScreen *s in [NSScreen screens]) {
            if (NSMouseInRect(mouse, [s frame], NO)) { screen = s; break; }
        }
        if (screen == nil) return;
        NSRect visible = [screen visibleFrame];
        CGFloat x = visible.origin.x + (visible.size.width - width) / 2.0;
        CGFloat y = visible.origin.y + visible.size.height - height - top;
        [window setFrame:NSMakeRect(x, y, width, height) display:NO animate:NO];
    };
    // dispatch_sync onto the main queue from the main thread would deadlock.
    if ([NSThread isMainThread]) place(); else dispatch_sync(dispatch_get_main_queue(), place);
}
*/
import "C"

import "unsafe"

func purgeWebViewCaches(nativeWindow unsafe.Pointer) { C.purgeWebViewCachesNative(nativeWindow) }
func killWebContent(nativeWindow unsafe.Pointer)     { C.killWebContentNative(nativeWindow) }
func relieveMallocPressure()                         { C.relieveMallocPressureNative() }

// KeepPanelOnDeactivate stops AppKit from auto-hiding a panel when the app
// activation changes, so only the app decides when spotlight hides.
func KeepPanelOnDeactivate(nativeWindow unsafe.Pointer) {
	if nativeWindow != nil {
		C.keepPanelOnDeactivateNative(nativeWindow)
	}
}

// PlaceTopCentre positions a window like macOS Spotlight on the screen under
// the mouse. Reports whether it handled placement natively. Synchronous, so the
// window is in place before it is shown; safe from any thread.
func PlaceTopCentre(nativeWindow unsafe.Pointer, width, height, top int) bool {
	if nativeWindow == nil {
		return false
	}
	C.placeTopCentreNative(nativeWindow, C.int(width), C.int(height), C.int(top))
	return true
}

// BringToFront is handled by Wails' panel show/focus on macOS.
func BringToFront(unsafe.Pointer) {}
