"""Exercise the game's local AppKit monitor with a hidden window and no physical input."""
from pathlib import Path
import subprocess
import tempfile


def main():
    monitor = Path(__file__).resolve().parents[2]/"game/magic/inputmanager/click_darwin.m"
    with tempfile.TemporaryDirectory(prefix="shelf-drag-") as temp:
        harness = Path(temp)/"drag.m"
        harness.write_text(r"""
#import <AppKit/AppKit.h>
#include <assert.h>

void installGameClickMonitor(void);
int readGameClick(int event, double *x, double *y, double *w, double *h);

static void sendPoint(NSWindow *win, NSEventType kind, double x, double y) {
    NSEvent *e = [NSEvent mouseEventWithType:kind location:NSMakePoint(x, 200-y)
        modifierFlags:0 timestamp:NSProcessInfo.processInfo.systemUptime
        windowNumber:win.windowNumber context:nil eventNumber:0 clickCount:1 pressure:1];
    [NSApp sendEvent:e];
}

static void expect(int slot, double expectedX, double expectedY) {
    double x, y, w, h;
    assert(readGameClick(slot, &x, &y, &w, &h));
    assert(x == expectedX && y == expectedY && w == 320 && h == 200);
    assert(!readGameClick(slot, &x, &y, &w, &h));
}

int main(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyProhibited];
        NSWindow *win = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 320, 200)
            styleMask:NSWindowStyleMaskBorderless backing:NSBackingStoreBuffered defer:NO];
        installGameClickMonitor();
        dispatch_async(dispatch_get_main_queue(), ^{
            // All three events arrive before the next game update.
            sendPoint(win, NSEventTypeLeftMouseDown, 198, 103);
            sendPoint(win, NSEventTypeLeftMouseDragged, 211, 103);
            sendPoint(win, NSEventTypeLeftMouseUp, 219, 103);
            expect(0, 198, 103);
            expect(2, 219, 103);

            // Quick dropdown drag. Right-click help has a separate slot.
            sendPoint(win, NSEventTypeLeftMouseDown, 252, 45);
            sendPoint(win, NSEventTypeLeftMouseUp, 252, 107);
            sendPoint(win, NSEventTypeRightMouseDown, 219, 135);
            expect(1, 219, 135);
            expect(0, 252, 45);
            expect(2, 252, 107);

            // A fresh press discards an unconsumed release. Dropping outside
            // the window must still report the actual out-of-bounds point.
            sendPoint(win, NSEventTypeLeftMouseUp, 219, 103);
            sendPoint(win, NSEventTypeLeftMouseDown, 198, 151);
            double x, y, w, h;
            assert(!readGameClick(2, &x, &y, &w, &h));
            sendPoint(win, NSEventTypeLeftMouseUp, 330, 152);
            expect(0, 198, 151);
            expect(2, 330, 152);
            puts("AppKit press, drag, release, right click and cancellation passed.");
            exit(0);
        });
        [NSApp run];
    }
    return 1;
}
""")
        binary = Path(temp)/"check"
        subprocess.run(["xcrun", "clang", "-Wall", "-Werror", "-framework", "AppKit",
                        monitor, harness, "-o", binary], check=True)
        subprocess.run([binary], cwd=temp, check=True, timeout=15)


if __name__ == "__main__":
    main()
