package hotkey

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Carbon -framework Foundation
#import <Carbon/Carbon.h>

static int hotkey1_triggered = 0;
static int hotkey2_triggered = 0;

OSStatus hotKeyHandler(EventHandlerCallRef nextHandler, EventRef theEvent, void *userData) {
    EventHotKeyID hotKeyID;
    GetEventParameter(theEvent, kEventParamDirectObject, typeEventHotKeyID, NULL, sizeof(hotKeyID), NULL, &hotKeyID);
    
    if (hotKeyID.id == 1) {
        hotkey1_triggered = 1;
    } else if (hotKeyID.id == 2) {
        hotkey2_triggered = 1;
    }
    return noErr;
}

void setupHotKeys() {
    EventHotKeyRef hotKeyRef1, hotKeyRef2;
    EventHotKeyID hotKeyID1, hotKeyID2;
    EventTypeSpec eventType;
    
    eventType.eventClass = kEventClassKeyboard;
    eventType.eventKind = kEventHotKeyPressed;
    
    InstallApplicationEventHandler(NewEventHandlerUPP(hotKeyHandler), 1, &eventType, NULL, NULL);
    
    // Hotkey 1: Cmd + Ctrl + P (keycode 35 = P) - Show window
    hotKeyID1.signature = 'mOTP';
    hotKeyID1.id = 1;
    RegisterEventHotKey(35, cmdKey + controlKey, hotKeyID1, 
                       GetApplicationEventTarget(), 0, &hotKeyRef1);
    
    // Hotkey 2: Cmd + Ctrl + O (keycode 31 = O) - Auto-type
    hotKeyID2.signature = 'mOTP';
    hotKeyID2.id = 2;
    RegisterEventHotKey(31, cmdKey + controlKey, hotKeyID2, 
                       GetApplicationEventTarget(), 0, &hotKeyRef2);
}

int checkHotKey1() {
    int result = hotkey1_triggered;
    hotkey1_triggered = 0;
    return result;
}

int checkHotKey2() {
    int result = hotkey2_triggered;
    hotkey2_triggered = 0;
    return result;
}
*/
import "C"
import "time"

func Register(showWindowCallback func(), autoTypeCallback func()) {
	C.setupHotKeys()
	
	go func() {
		for {
			if C.checkHotKey1() == 1 {
				showWindowCallback()
			}
			if C.checkHotKey2() == 1 {
				autoTypeCallback()
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
}
