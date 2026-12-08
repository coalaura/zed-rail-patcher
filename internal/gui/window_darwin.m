#import <Cocoa/Cocoa.h>
#include <string.h>

static NSWindow *window;
static NSTextView *text;
static NSTextField *status;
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

		window = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 560, 332) styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable backing:NSBackingStoreBuffered defer:NO];
		window.releasedWhenClosed = NO;
		window.title = [NSString stringWithUTF8String:title];
		delegate = [RailDelegate new];
		window.delegate = delegate;

		NSView *view = window.contentView;
		NSTextField *heading = [NSTextField labelWithString:@"Zed activity bar"];
		heading.font = [NSFont boldSystemFontOfSize:23];
		heading.frame = NSMakeRect(20, 282, 520, 32);
		[view addSubview:heading];

		status = [NSTextField labelWithString:@"Preparing"];
		status.textColor = [NSColor secondaryLabelColor];
		status.frame = NSMakeRect(20, 252, 520, 20);
		[view addSubview:status];

		bar = [[NSProgressIndicator alloc] initWithFrame:NSMakeRect(20, 225, 520, 16)];
		bar.indeterminate = NO;
		bar.maxValue = 100;
		[view addSubview:bar];

		NSScrollView *scroll = [[NSScrollView alloc] initWithFrame:NSMakeRect(20, 55, 520, 152)];
		scroll.borderType = NSBezelBorder;
		scroll.hasVerticalScroller = YES;
		scroll.autohidesScrollers = YES;
		text = [[NSTextView alloc] initWithFrame:NSMakeRect(0, 0, 508, 173)];
		text.editable = NO;
		text.font = [NSFont monospacedSystemFontOfSize:12 weight:NSFontWeightRegular];
		text.textContainerInset = NSMakeSize(6, 6);
		scroll.documentView = text;
		[view addSubview:scroll];

		button = [NSButton buttonWithTitle:@"Close" target:delegate action:@selector(closeWindow:)];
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

		while ((event = [NSApp nextEventMatchingMask:NSEventMaskAny untilDate:[NSDate distantPast] inMode:NSDefaultRunLoopMode dequeue:YES])) {
			[NSApp sendEvent:event];
		}

		[NSApp updateWindows];
		return !closed;
	}
}

void rail_update(const char *heading, const char *log, int percent, int finished) {
	@autoreleasepool {
		status.stringValue = [NSString stringWithUTF8String:heading];
		text.string = [NSString stringWithUTF8String:log];
		[text scrollRangeToVisible:NSMakeRange(text.string.length, 0)];
		bar.doubleValue = percent;
		done = finished;
		button.enabled = done;
	}
}

char *rail_pick(void) {
	@autoreleasepool {
		NSOpenPanel *panel = [NSOpenPanel openPanel];
		panel.title = @"Select the installed Zed.app";
		panel.canChooseDirectories = NO;
		panel.canChooseFiles = YES;
		panel.treatsFilePackagesAsDirectories = NO;

		if ([panel runModal] != NSModalResponseOK) {
			return NULL;
		}

		return strdup(panel.URL.fileSystemRepresentation);
	}
}

int rail_confirm(const char *title, const char *detail, const char *action) {
	@autoreleasepool {
		NSAlert *alert = [[NSAlert alloc] init];
		alert.alertStyle = NSAlertStyleInformational;
		alert.messageText = [NSString stringWithUTF8String:title];
		alert.informativeText = [NSString stringWithUTF8String:detail];

		NSButton *accept = [alert addButtonWithTitle:[NSString stringWithUTF8String:action]];
		NSButton *cancel = [alert addButtonWithTitle:@"Cancel"];
		accept.keyEquivalent = @"";
		cancel.keyEquivalent = @"\r";

		BOOL confirmed = [alert runModal] == NSAlertFirstButtonReturn;
		[alert release];
		return confirmed;
	}
}
