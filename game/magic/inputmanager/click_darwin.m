//go:build darwin && cgo

#import <AppKit/AppKit.h>
#include <pthread.h>
#include <time.h>

// GLFW can sample the physical cursor before or after a delivered event.
// A drag needs both endpoints, even if they arrive between the same two ticks.
enum { LeftDown, RightDown, LeftUp, EventCount };
typedef struct {
    double x, y, width, height;
    double timestamp;
} GameClick;

static pthread_mutex_t clickLock = PTHREAD_MUTEX_INITIALIZER;
static GameClick clicks[EventCount];

void installGameClickMonitor(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown | NSEventMaskLeftMouseUp
            handler:^NSEvent *(NSEvent *event) {
                NSView *view = event.window.contentView;
                if (!view) return event;
                NSPoint p = [view convertPoint:event.locationInWindow fromView:nil];
                NSRect r = view.bounds;
                // A release outside the window must cancel the drag.
                int slot = event.type == NSEventTypeLeftMouseUp ? LeftUp :
                           event.type == NSEventTypeRightMouseDown ? RightDown : LeftDown;
                if (slot != LeftUp && !NSPointInRect(p, r)) return event;
                if (NSIsEmptyRect(r)) return event;
                GameClick click = {p.x - NSMinX(r), view.isFlipped ? p.y - NSMinY(r) : NSMaxY(r) - p.y,
                                   NSWidth(r), NSHeight(r), (clock_gettime_nsec_np(CLOCK_UPTIME_RAW) * 1e-9)};
                pthread_mutex_lock(&clickLock);
                if (slot == LeftDown) clicks[LeftUp].timestamp = 0;
                clicks[slot] = click;
                pthread_mutex_unlock(&clickLock);
                return event;
            }];
    });
}

int readGameClick(int event, double *x, double *y, double *w, double *h) {
    if (event < 0 || event >= EventCount) return 0;
    pthread_mutex_lock(&clickLock);
    GameClick click = clicks[event];
    clicks[event].timestamp = 0;
    pthread_mutex_unlock(&clickLock);
    if (!click.timestamp || (clock_gettime_nsec_np(CLOCK_UPTIME_RAW) * 1e-9) - click.timestamp > 0.5) return 0;
    *x = click.x;
    *y = click.y;
    *w = click.width;
    *h = click.height;
    return 1;
}
