//go:build darwin

package theme

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework Security
#import <Foundation/Foundation.h>
#import <Security/Security.h>
#include <stdlib.h>

// This program's Team ID from its own signature, or NULL (ad hoc, unsigned).
static char *goobThemeTeam(void) {
	SecCodeRef code = NULL;
	if (SecCodeCopySelf(kSecCSDefaultFlags, &code) != errSecSuccess || !code) return NULL;
	SecStaticCodeRef st = NULL;
	char *out = NULL;
	if (SecCodeCopyStaticCode(code, kSecCSDefaultFlags, &st) == errSecSuccess && st) {
		CFDictionaryRef d = NULL;
		if (SecCodeCopySigningInformation(st, kSecCSSigningInformation, &d) == errSecSuccess && d) {
			CFTypeRef t = CFDictionaryGetValue(d, kSecCodeInfoTeamIdentifier);
			if (t && CFGetTypeID(t) == CFStringGetTypeID()) {
				char buf[64];
				if (CFStringGetCString((CFStringRef)t, buf, sizeof buf, kCFStringEncodingUTF8)) out = strdup(buf);
			}
			CFRelease(d);
		}
		CFRelease(st);
	}
	CFRelease(code);
	return out;
}

// The App Group container's path (created by the call if missing), or NULL.
static char *goobThemeGroupContainer(const char *group) {
	@autoreleasepool {
		NSURL *u = [[NSFileManager defaultManager]
			containerURLForSecurityApplicationGroupIdentifier:[NSString stringWithUTF8String:group]];
		return u ? strdup(u.fileSystemRepresentation) : NULL;
	}
}
*/
import "C"

import (
	"path/filepath"
	"regexp"
	"sync"
	"unsafe"
)

var teamPattern = regexp.MustCompile(`^[A-Z0-9]{10}$`)

var groupFolder = sync.OnceValue(func() string {
	t := C.goobThemeTeam()
	if t == nil {
		return ""
	}
	team := C.GoString(t)
	C.free(unsafe.Pointer(t))
	if !teamPattern.MatchString(team) {
		return ""
	}
	g := C.CString(team + ".dev.goob")
	defer C.free(unsafe.Pointer(g))
	p := C.goobThemeGroupContainer(g)
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return filepath.Join(C.GoString(p), "config")
})

func systemFolder() (string, error) {
	if d := groupFolder(); d != "" {
		return d, nil
	}
	return fallbackFolder()
}
