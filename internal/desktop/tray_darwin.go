//go:build darwin

package desktop

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#include <stdlib.h>

// Same trick as kora-os: macOS restores a status item's position from
// "NSStatusItem Preferred Position <autosaveName>" (points from the right edge).
// Writing Battery's position + one slot and then naming our item places it
// right next to the battery — visible even on notched Macs whose crowded
// menu bars push new items behind the notch.
static void pinTrayNextToBatteryNative(const char* cname) {
    NSString *name = [NSString stringWithUTF8String:cname];
    NSDictionary *cc = [[NSUserDefaults standardUserDefaults] persistentDomainForName:@"com.apple.controlcenter"];
    NSNumber *battery = cc[@"NSStatusItem Preferred Position Battery"];
    NSInteger position = (battery != nil && [battery integerValue] > 0) ? [battery integerValue] + 38 : 240;
    [[NSUserDefaults standardUserDefaults] setInteger:position
                                               forKey:[@"NSStatusItem Preferred Position " stringByAppendingString:name]];

    dispatch_async(dispatch_get_main_queue(), ^{
        @autoreleasepool {
            for (NSWindow *window in [NSApp windows]) {
                if (![window isKindOfClass:NSClassFromString(@"NSStatusBarWindow")]) continue;
                id item = [window valueForKey:@"statusItem"];
                if ([item isKindOfClass:[NSStatusItem class]]) {
                    [(NSStatusItem *)item setAutosaveName:name];
                }
            }
        }
    });
}
static void setDockBadgeNative(const char* clabel) {
    NSString *label = [NSString stringWithUTF8String:clabel];
    dispatch_async(dispatch_get_main_queue(), ^{
        [[NSApp dockTile] setBadgeLabel:([label length] ? label : nil)];
    });
}

// Regular = Dock icon + ⌘Tab; Accessory = menu-bar/tray app only.
static void setDockIconVisibleNative(int visible) {
    void (^apply)(void) = ^{
        [NSApp setActivationPolicy:(visible ? NSApplicationActivationPolicyRegular : NSApplicationActivationPolicyAccessory)];
    };
    if ([NSThread isMainThread]) apply(); else dispatch_async(dispatch_get_main_queue(), apply);
}

// Login items opened via SMAppService get no CLI args; the launch Apple Event
// tells us instead (same check as kora-os).
static int launchedAsLoginItemNative(void) {
    @autoreleasepool {
        NSAppleEventDescriptor *event = [[NSAppleEventManager sharedAppleEventManager] currentAppleEvent];
        if (event != nil && [event eventID] == kAEOpenApplication) {
            NSAppleEventDescriptor *prop = [event paramDescriptorForKeyword:keyAEPropData];
            if (prop != nil && [prop enumCodeValue] == keyAELaunchedAsLogInItem) return 1;
        }
        return 0;
    }
}
*/
import "C"

import "unsafe"

// PinTrayNextToBattery moves the app's menu bar item next to the battery icon.
func PinTrayNextToBattery(autosaveName string) {
	cname := C.CString(autosaveName)
	defer C.free(unsafe.Pointer(cname))
	C.pinTrayNextToBatteryNative(cname)
}

// LaunchedAsLoginItem reports whether macOS started the app as a login item.
// Only meaningful during startup (ApplicationStarted).
func LaunchedAsLoginItem() bool { return C.launchedAsLoginItemNative() != 0 }

// SetDockBadge sets the Dock icon badge ("" clears it).
func SetDockBadge(label string) {
	cl := C.CString(label)
	defer C.free(unsafe.Pointer(cl))
	C.setDockBadgeNative(cl)
}

// SetDockIconVisible switches between a regular app and a tray-only app.
func SetDockIconVisible(visible bool) {
	v := 0
	if visible {
		v = 1
	}
	C.setDockIconVisibleNative(C.int(v))
}
