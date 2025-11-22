package accessibility

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework ApplicationServices
#import <ApplicationServices/ApplicationServices.h>

int checkAccessibility() {
    return AXIsProcessTrusted() ? 1 : 0;
}

void requestAccessibility() {
    NSDictionary *options = @{(__bridge id)kAXTrustedCheckOptionPrompt: @YES};
    AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)options);
}
*/
import "C"

// IsEnabled checks if accessibility permissions are granted
func IsEnabled() bool {
	return C.checkAccessibility() == 1
}

// Request triggers the macOS permission prompt
func Request() {
	C.requestAccessibility()
}
