//go:build darwin

package mediasource

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework Security
#import <Foundation/Foundation.h>
#import <Security/Security.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <bsm/libbsm.h>

static char *goobCopyString(CFStringRef s) {
	if (!s) return NULL;
	CFIndex n = CFStringGetMaximumSizeForEncoding(CFStringGetLength(s), kCFStringEncodingUTF8) + 1;
	char *out = malloc(n);
	if (!CFStringGetCString(s, out, n, kCFStringEncodingUTF8)) { free(out); return NULL; }
	return out;
}

// The signing identifier and Team ID of a static code object (either may come back NULL).
static void goobStaticInfo(SecStaticCodeRef st, char **ident, char **team) {
	CFDictionaryRef d = NULL;
	if (SecCodeCopySigningInformation(st, kSecCSSigningInformation, &d) != errSecSuccess || !d) return;
	CFTypeRef i = CFDictionaryGetValue(d, kSecCodeInfoIdentifier);
	CFTypeRef t = CFDictionaryGetValue(d, kSecCodeInfoTeamIdentifier);
	if (i && CFGetTypeID(i) == CFStringGetTypeID()) *ident = goobCopyString((CFStringRef)i);
	if (t && CFGetTypeID(t) == CFStringGetTypeID()) *team = goobCopyString((CFStringRef)t);
	CFRelease(d);
}

// This program's own signing identifier and Team ID (SecCodeCopySelf).
static void goobOwn(char **ident, char **team) {
	SecCodeRef code = NULL;
	if (SecCodeCopySelf(kSecCSDefaultFlags, &code) != errSecSuccess || !code) return;
	SecStaticCodeRef st = NULL;
	if (SecCodeCopyStaticCode(code, kSecCSDefaultFlags, &st) == errSecSuccess && st) {
		goobStaticInfo(st, ident, team);
		CFRelease(st);
	}
	CFRelease(code);
}

// The App Group container's path (the call creates the container when it doesn't exist yet), or NULL.
static char *goobGroupContainer(const char *group) {
	@autoreleasepool {
		NSURL *u = [[NSFileManager defaultManager]
			containerURLForSecurityApplicationGroupIdentifier:[NSString stringWithUTF8String:group]];
		return u ? strdup(u.fileSystemRepresentation) : NULL;
	}
}

static int goobPeerUID(int fd, uid_t *uid) {
	gid_t gid;
	return getpeereid(fd, uid, &gid);
}

// The running code at the other end of a Unix socket, named by its audit token (LOCAL_PEERTOKEN), not by a
// process id that could be reused.
static SecCodeRef goobPeerCode(int fd) {
	audit_token_t token;
	socklen_t len = sizeof(token);
	if (getsockopt(fd, SOL_LOCAL, LOCAL_PEERTOKEN, &token, &len) != 0) return NULL;
	CFDataRef data = CFDataCreate(NULL, (const UInt8 *)&token, sizeof(token));
	const void *keys[] = { kSecGuestAttributeAudit };
	const void *vals[] = { data };
	CFDictionaryRef attrs = CFDictionaryCreate(NULL, keys, vals, 1, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	SecCodeRef code = NULL;
	OSStatus s = SecCodeCopyGuestWithAttributes(NULL, attrs, kSecCSDefaultFlags, &code);
	CFRelease(attrs);
	CFRelease(data);
	return s == errSecSuccess ? code : NULL;
}

// 1 when the peer's running code satisfies the requirement (text), 0 when it doesn't, -1 when it can't be read.
static int goobPeerSatisfies(int fd, const char *requirement) {
	SecCodeRef code = goobPeerCode(fd);
	if (!code) return -1;
	CFStringRef text = CFStringCreateWithCString(NULL, requirement, kCFStringEncodingUTF8);
	SecRequirementRef req = NULL;
	int ok = 0;
	if (text && SecRequirementCreateWithString(text, kSecCSDefaultFlags, &req) == errSecSuccess && req) {
		ok = SecCodeCheckValidity(code, kSecCSDefaultFlags, req) == errSecSuccess;
		CFRelease(req);
	} else ok = -1;
	if (text) CFRelease(text);
	CFRelease(code);
	return ok;
}

// What the peer's program file on disk is signed as (for "was updated while it was running").
static void goobPeerStatic(int fd, char **ident, char **team) {
	SecCodeRef code = goobPeerCode(fd);
	if (!code) return;
	SecStaticCodeRef st = NULL;
	if (SecCodeCopyStaticCode(code, kSecCSDefaultFlags, &st) == errSecSuccess && st) {
		goobStaticInfo(st, ident, team);
		CFRelease(st);
	}
	CFRelease(code);
}
*/
import "C"

import (
	"path/filepath"
	"regexp"
	"sync"
	"unsafe"
)

// sun_path on macOS: 104 bytes with the terminating zero.
const sunPathSize = 104

var teamPattern = regexp.MustCompile(`^[A-Z0-9]{10}$`)

type identity struct{ id, team string }

var ownOnce = sync.OnceValue(func() identity {
	var id, team *C.char
	C.goobOwn(&id, &team)
	defer C.free(unsafe.Pointer(id))
	defer C.free(unsafe.Pointer(team))
	return identity{goStr(id), goStr(team)}
})

func goStr(s *C.char) string {
	if s == nil {
		return ""
	}
	return C.GoString(s)
}

// OwnIdentity is this program's signing identifier and Team ID, read from its own signature. team is "" for an ad
// hoc or unsigned build.
func OwnIdentity() (identifier, team string) {
	o := ownOnce()
	if !teamPattern.MatchString(o.team) {
		return o.id, ""
	}
	return o.id, o.team
}

func runtimeFolder() (string, error) {
	_, team := OwnIdentity()
	if team == "" {
		return "", ErrNotSigned
	}
	g := C.CString(team + ".dev.goob")
	defer C.free(unsafe.Pointer(g))
	p := C.goobGroupContainer(g)
	if p == nil {
		return "", ErrNoEntitlement
	}
	base := C.GoString(p)
	C.free(unsafe.Pointer(p))
	return ensureFolder(filepath.Join(base, "run"))
}

func peerUID(fd uintptr) (int, bool) {
	var uid C.uid_t
	if C.goobPeerUID(C.int(fd), &uid) != 0 {
		return 0, false
	}
	return int(uid), true
}

func peerSatisfies(fd uintptr, requirement string) bool {
	r := C.CString(requirement)
	defer C.free(unsafe.Pointer(r))
	return C.goobPeerSatisfies(C.int(fd), r) == 1
}

func peerStatic(fd uintptr) identity {
	var id, team *C.char
	C.goobPeerStatic(C.int(fd), &id, &team)
	defer C.free(unsafe.Pointer(id))
	defer C.free(unsafe.Pointer(team))
	return identity{goStr(id), goStr(team)}
}
