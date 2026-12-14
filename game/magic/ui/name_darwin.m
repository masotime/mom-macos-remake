//go:build darwin && !ios && cgo

#import <AppKit/AppKit.h>
#include "_cgo_export.h"

// The native input method owns Command shortcuts while it is first
// responder. Only handle Select All and Paste inside this app, for the
// lifetime of the focused name. Pass ordinary text through to the IME.
void setNameShortcuts(uintptr_t target) {
    dispatch_async(dispatch_get_main_queue(), ^{
        static id monitor;
        static uintptr_t active;
        if (monitor) {
            [NSEvent removeMonitor:monitor];
            monitor = nil;
            releaseGameNameInput(active);
        }
        active = target;
        if (!target) return;
        monitor = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown
            handler:^NSEvent *(NSEvent *event) {
                NSEventModifierFlags flags = event.modifierFlags;
                if (!(flags & NSEventModifierFlagCommand) ||
                    (flags & (NSEventModifierFlagControl | NSEventModifierFlagOption | NSEventModifierFlagShift))) return event;
                NSString *key = event.charactersIgnoringModifiers.lowercaseString;
                if ([key isEqualToString:@"a"]) {
                    gameNameCommand(target, NULL);
                } else if ([key isEqualToString:@"v"]) {
                    NSString *text = [NSPasteboard.generalPasteboard stringForType:NSPasteboardTypeString];
                    if (text.length > 256) {
                        text = [text substringWithRange:[text rangeOfComposedCharacterSequencesForRange:NSMakeRange(0, 256)]];
                    }
                    if (text.length && text.UTF8String) gameNameCommand(target, (char *)text.UTF8String);
                } else {
                    return event;
                }
                return nil;
            }];
    });
}
