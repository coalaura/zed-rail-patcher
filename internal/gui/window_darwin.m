#import <Cocoa/Cocoa.h>
static NSWindow *window;
static NSTextView *text;
static NSProgressIndicator *bar;
static NSButton *button;
static BOOL done, closed;
@interface RailDelegate : NSObject <NSWindowDelegate>
- (void)closeWindow:(id)sender;
@end
@implementation RailDelegate
- (BOOL)windowShouldClose:(id)sender {
  return done;
}
- (void)windowWillClose:(NSNotification *)note {
  closed = YES;
}
- (void)closeWindow:(id)sender {
  [window performClose:nil];
}
@end
static RailDelegate *delegate;
int rail_open(const char *title) {
  @autoreleasepool {
    [NSApplication sharedApplication];
    [NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
    window = [[NSWindow alloc]
        initWithContentRect:NSMakeRect(0, 0, 560, 278)
                  styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable
                    backing:NSBackingStoreBuffered
                      defer:NO];
    window.releasedWhenClosed = NO;
    window.title = [NSString stringWithUTF8String:title];
    delegate = [RailDelegate new];
    window.delegate = delegate;
    NSView *view = window.contentView;
    bar = [[NSProgressIndicator alloc]
        initWithFrame:NSMakeRect(16, 240, 528, 20)];
    bar.indeterminate = NO;
    bar.maxValue = 100;
    [view addSubview:bar];
    NSScrollView *scroll =
        [[NSScrollView alloc] initWithFrame:NSMakeRect(16, 55, 528, 173)];
    scroll.hasVerticalScroller = YES;
    text = [[NSTextView alloc] initWithFrame:NSMakeRect(0, 0, 508, 173)];
    text.editable = NO;
    text.font = [NSFont systemFontOfSize:13];
    scroll.documentView = text;
    [view addSubview:scroll];
    button = [NSButton buttonWithTitle:@"Close"
                                target:delegate
                                action:@selector(closeWindow:)];
    button.frame = NSMakeRect(460, 12, 84, 30);
    button.enabled = NO;
    [view addSubview:button];
    [window center];
    [NSApp finishLaunching];
    [window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
    return 1;
  }
}
int rail_poll(void) {
  @autoreleasepool {
    NSEvent *event;
    while ((event = [NSApp nextEventMatchingMask:NSEventMaskAny
                                       untilDate:[NSDate distantPast]
                                          inMode:NSDefaultRunLoopMode
                                         dequeue:YES]))
      [NSApp sendEvent:event];
    [NSApp updateWindows];
    return !closed;
  }
}
void rail_update(const char *s, int p, int finished) {
  @autoreleasepool {
    text.string = [NSString stringWithUTF8String:s];
    [text scrollRangeToVisible:NSMakeRange(text.string.length, 0)];
    bar.doubleValue = p;
    done = finished;
    button.enabled = done;
  }
}
#include <string.h>
char *rail_pick(void) {
  @autoreleasepool {
    NSOpenPanel *p = [NSOpenPanel openPanel];
    p.title = @"Select the installed Zed.app";
    p.canChooseDirectories = NO;
    p.canChooseFiles = YES;
    p.treatsFilePackagesAsDirectories = NO;
    if ([p runModal] != NSModalResponseOK)
      return NULL;
    return strdup(p.URL.fileSystemRepresentation);
  }
}
