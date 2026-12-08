#import <Cocoa/Cocoa.h>
#include <string.h>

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
