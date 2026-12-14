"""Run the Mac name editor's actual event handler with an isolated pasteboard."""
from pathlib import Path
import subprocess
import tempfile


def main():
    source = Path(__file__).resolve().parents[2]/"game/magic/ui/name_darwin.m"
    # The normal callback targets a Go channel. Here we count the messages
    # AppKit sends and check the name that crosses the language boundary.
    native = source.read_text()
    assert native.count("NSPasteboard.generalPasteboard") == 1
    native = native.replace("NSPasteboard.generalPasteboard", "board")
    with tempfile.TemporaryDirectory(prefix="name-shortcuts-") as work:
        folder = Path(work)
        (folder/"_cgo_export.h").write_text("""
static NSPasteboard *board;
static unsigned selection, paste, released;
static void gameNameCommand(uintptr_t field, char *value) {
    assert(field == 42);
    if (!value) { ++selection; return; }
    assert(!strcmp(value, "Étoile\\n"));
    ++paste;
}
static void releaseGameNameInput(uintptr_t field) {
    assert(field == 42);
    ++released;
}
""")
        test = folder/"name_check.m"
        test.write_text(native + r"""
static void key(NSString *letter, NSEventModifierFlags modifiers) {
    NSEvent *event = [NSEvent keyEventWithType:NSEventTypeKeyDown
        location:NSZeroPoint modifierFlags:modifiers timestamp:0 windowNumber:0 context:nil
        characters:letter charactersIgnoringModifiers:letter isARepeat:NO
        keyCode:[letter isEqual:@"a"] ? 0 : 9];
    [NSApp sendEvent:event];
}

int main(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyProhibited];
        board = [NSPasteboard pasteboardWithUniqueName];
        assert([board setString:@"Étoile\n" forType:NSPasteboardTypeString]);
        setNameShortcuts(42);
        dispatch_async(dispatch_get_main_queue(), ^{
            key(@"a", NSEventModifierFlagCommand);
            key(@"v", NSEventModifierFlagCommand);
            assert(selection == 1 && paste == 1 && released == 0);
            key(@"v", NSEventModifierFlagCommand | NSEventModifierFlagControl);
            key(@"a", 0);
            assert(selection == 1 && paste == 1);
            setNameShortcuts(0);
            dispatch_async(dispatch_get_main_queue(), ^{
                key(@"v", NSEventModifierFlagCommand);
                assert(selection == 1 && paste == 1 && released == 1);
                [board releaseGlobally];
                puts("AppKit Select All and Paste passed. Private pasteboard, one focused name, released on blur.");
                exit(0);
            });
        });
        [NSApp run];
    }
    return 1;
}
""")
        binary = folder/"check"
        subprocess.run(["xcrun", "clang", "-Wall", "-Werror", "-framework", "AppKit", test, "-o", binary], check=True)
        subprocess.run([binary], check=True, timeout=15)


if __name__ == "__main__":
    main()
