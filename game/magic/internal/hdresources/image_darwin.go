//go:build darwin && !ios && cgo

package hdresources

/*
#cgo LDFLAGS: -framework ImageIO -framework CoreGraphics -framework CoreFoundation
#include <ImageIO/ImageIO.h>
#include <string.h>

// Drawing through a bitmap context would premultiply and round the green
// channel before the team tint. Copy ImageIO's straight RGBA samples instead.
static void *readJXL(const void *bytes, int length, int *width, int *height) {
    CFDataRef data = CFDataCreateWithBytesNoCopy(NULL, bytes, length, kCFAllocatorNull);
    if (!data) return NULL;
    CGImageSourceRef src = CGImageSourceCreateWithData(data, NULL);
    CFRelease(data);
    if (!src) return NULL;
    CFStringRef type = CGImageSourceGetType(src);
    CGImageRef im = type && CFEqual(type, CFSTR("public.jpeg-xl")) ?
        CGImageSourceCreateImageAtIndex(src, 0, NULL) : NULL;
    CFRelease(src);
    if (!im) return NULL;
    size_t w = CGImageGetWidth(im), h = CGImageGetHeight(im);
    if (!w || !h || w > 16384 || h > 16384 || w*h > (1<<26) ||
        CGImageGetBitsPerComponent(im) != 8 || CGImageGetBitsPerPixel(im) != 32 ||
        CGImageGetBytesPerRow(im) < w*4) {
        CGImageRelease(im);
        return NULL;
    }
    *width = (int)w;
    *height = (int)h;
    return im;
}

static int copyJXL(void *handle, unsigned char *out) {
    CGImageRef im = handle;
    size_t w = CGImageGetWidth(im), h = CGImageGetHeight(im), pitch = CGImageGetBytesPerRow(im);
    CGImageAlphaInfo alpha = CGImageGetAlphaInfo(im);
    CFDataRef pixels = CGDataProviderCopyData(CGImageGetDataProvider(im));
    int ok = pixels && CFDataGetLength(pixels) >= pitch*h &&
        (alpha == kCGImageAlphaLast || alpha == kCGImageAlphaNoneSkipLast) &&
        (CGImageGetBitmapInfo(im) & kCGBitmapByteOrderMask) != kCGBitmapByteOrder32Little;
    if (ok) {
        const unsigned char *row = CFDataGetBytePtr(pixels);
        for (size_t y = 0; y < h; y++, row += pitch, out += w*4) {
            memcpy(out, row, w*4);
            if (alpha == kCGImageAlphaNoneSkipLast)
                for (size_t i = 3; i < w*4; i+=4) out[i] = 255;
        }
    }
    if (pixels) CFRelease(pixels);
    CGImageRelease(im);
    return ok;
}
*/
import "C"
import (
	"errors"
	"image"
	"runtime"
	"unsafe"
)

func init() { decodeJXL = nativeImage }

func nativeImage(data []byte) (*image.NRGBA, error) {
	if len(data) == 0 || len(data) > 128<<20 {
		return nil, errors.New("invalid JPEG XL length")
	}
	var w, h C.int
	var pin runtime.Pinner
	pin.Pin(&data[0])
	defer pin.Unpin()
	handle := C.readJXL(unsafe.Pointer(&data[0]), C.int(len(data)), &w, &h)
	if handle == nil {
		return nil, errors.New("ImageIO could not decode JPEG XL")
	}
	im := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	if C.copyJXL(handle, (*C.uchar)(unsafe.Pointer(&im.Pix[0]))) == 0 {
		return nil, errors.New("unexpected JPEG XL pixel layout")
	}
	return im, nil
}
