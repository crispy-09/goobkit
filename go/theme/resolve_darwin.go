//go:build darwin

package theme

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework AppKit -framework ImageIO -framework CoreGraphics
#import <Foundation/Foundation.h>
#import <AppKit/AppKit.h>
#import <ImageIO/ImageIO.h>
#include <stdlib.h>

// AppleAccentColor from the global preferences: 1 and the value when set, 0 when not set ("Multicolour").
static int goobAccentIndex(int *out) {
	CFPreferencesAppSynchronize(kCFPreferencesAnyApplication);
	CFPropertyListRef v = CFPreferencesCopyAppValue(CFSTR("AppleAccentColor"), kCFPreferencesAnyApplication);
	if (!v) return 0;
	int ok = 0;
	if (CFGetTypeID(v) == CFNumberGetTypeID()) ok = CFNumberGetValue((CFNumberRef)v, kCFNumberIntType, out);
	else if (CFGetTypeID(v) == CFStringGetTypeID()) { *out = CFStringGetIntValue((CFStringRef)v); ok = 1; }
	CFRelease(v);
	return ok;
}

// NSColor.controlAccentColor in sRGB, for accent values this package doesn't know.
static unsigned int goobControlAccent(void) {
	@autoreleasepool {
		NSColor *c = [[NSColor controlAccentColor] colorUsingColorSpace:[NSColorSpace sRGBColorSpace]];
		if (!c) return 0;
		unsigned r = (unsigned)lround(c.redComponent * 255), g = (unsigned)lround(c.greenComponent * 255), b = (unsigned)lround(c.blueComponent * 255);
		return 0xff000000u | (r << 16) | (g << 8) | b;
	}
}

// The desktop picture of the main screen, or NULL.
static char *goobWallpaper(void) {
	@autoreleasepool {
		NSScreen *s = [NSScreen mainScreen] ?: [NSScreen screens].firstObject;
		if (!s) return NULL;
		NSURL *u = [[NSWorkspace sharedWorkspace] desktopImageURLForScreen:s];
		if (!u || !u.isFileURL) return NULL;
		return strdup(u.fileSystemRepresentation);
	}
}

// Decodes any picture ImageIO reads (JPEG, PNG, HEIC, …) as a thumbnail of at most max px, drawn in sRGB as RGBA.
// Returns the pixels (malloc'd) and their size, or NULL.
static unsigned char *goobThumbnail(const char *path, int max, int *w, int *h) {
	@autoreleasepool {
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		CGImageSourceRef src = CGImageSourceCreateWithURL((__bridge CFURLRef)url, NULL);
		if (!src) return NULL;
		NSDictionary *opts = @{
			(id)kCGImageSourceCreateThumbnailFromImageAlways: @YES,
			(id)kCGImageSourceCreateThumbnailWithTransform: @YES,
			(id)kCGImageSourceThumbnailMaxPixelSize: @(max),
			(id)kCGImageSourceShouldCacheImmediately: @NO,
		};
		CGImageRef img = CGImageSourceCreateThumbnailAtIndex(src, 0, (__bridge CFDictionaryRef)opts);
		CFRelease(src);
		if (!img) return NULL;
		*w = (int)CGImageGetWidth(img);
		*h = (int)CGImageGetHeight(img);
		unsigned char *px = calloc((size_t)(*w) * (*h) * 4, 1);
		CGColorSpaceRef cs = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
		CGContextRef ctx = CGBitmapContextCreate(px, *w, *h, 8, (size_t)(*w) * 4, cs, kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big);
		CGColorSpaceRelease(cs);
		if (!ctx) { free(px); CGImageRelease(img); return NULL; }
		CGContextDrawImage(ctx, CGRectMake(0, 0, *w, *h), img);
		CGContextRelease(ctx);
		CGImageRelease(img);
		return px;
	}
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

type systemInputs struct{}

// macOS's accent colours (the light variants of the system colours), by AppleAccentColor.
var macAccents = map[int]string{
	-1: "#8c8c8c", // Graphite
	0:  "#ff3b30", // Red
	1:  "#ff9500", // Orange
	2:  "#ffcc00", // Yellow
	3:  "#28cd41", // Green
	4:  "#007aff", // Blue
	5:  "#af52de", // Purple
	6:  "#ff2d55", // Pink
}

func (systemInputs) Accent() (string, bool) {
	var i C.int
	if C.goobAccentIndex(&i) == 0 {
		return macAccents[4], true // Multicolour: the system blue
	}
	if h, ok := macAccents[int(i)]; ok {
		return h, true
	}
	v := uint32(C.goobControlAccent())
	if v == 0 {
		return "", false
	}
	return fmt.Sprintf("#%06x", v&0xffffff), true
}

func (systemInputs) Wallpaper() (string, bool) {
	p := C.goobWallpaper()
	if p == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), true
}

func (systemInputs) WallpaperSeed(path string) (string, bool) {
	return seedFromFileImageIO(path)
}

// seedFromFileImageIO decodes with ImageIO, which also scales the picture down to 128 px while decoding.
func seedFromFileImageIO(path string) (string, bool) {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	var w, h C.int
	px := C.goobThumbnail(cp, 128, &w, &h)
	if px == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(px))
	n := int(w) * int(h)
	b := unsafe.Slice((*byte)(unsafe.Pointer(px)), n*4)
	argb := make([]uint32, n)
	for i := 0; i < n; i++ {
		r, g, bl, a := uint32(b[i*4]), uint32(b[i*4+1]), uint32(b[i*4+2]), uint32(b[i*4+3])
		argb[i] = a<<24 | r<<16 | g<<8 | bl
	}
	return SeedFromPixels(argb)
}
