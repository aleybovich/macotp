package auth

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework LocalAuthentication -framework Foundation
#import <LocalAuthentication/LocalAuthentication.h>
#import <Foundation/Foundation.h>

int authenticateUser(const char* reason) {
    LAContext *context = [[LAContext alloc] init];
    NSError *error = nil;
    
    if ([context canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:&error]) {
        dispatch_semaphore_t sema = dispatch_semaphore_create(0);
        __block BOOL success = NO;
        
        [context evaluatePolicy:LAPolicyDeviceOwnerAuthentication
                localizedReason:[NSString stringWithUTF8String:reason]
                reply:^(BOOL result, NSError *authError) {
                    success = result;
                    dispatch_semaphore_signal(sema);
                }];
        
        dispatch_semaphore_wait(sema, DISPATCH_TIME_FOREVER);
        return success ? 1 : 0;
    }
    
    return 0;
}
*/
import "C"

func Authenticate(reason string) bool {
	cReason := C.CString(reason)
	result := C.authenticateUser(cReason)
	return result == 1
}
