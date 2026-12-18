//go:build darwin && !ios && cgo

package cinema

/*
#cgo LDFLAGS: -framework AVFoundation -framework CoreMedia -framework CoreVideo -framework Foundation
#include <stdlib.h>
#include <CoreVideo/CoreVideo.h>
void *actorOpen(const char *path, int width, int height, int count);
void *actorRead(void *ctx, int n);
void actorRelease(void *p);

// CoreVideo uses different opaque buffer typedefs for its read-only
// accessors across SDK versions. Keep them on the C side.
typedef struct { unsigned char *data; size_t stride; } ActorPlane;
static ActorPlane actorPlane(void *p, size_t n) {
    return (ActorPlane){CVPixelBufferGetBaseAddressOfPlane(p, n), CVPixelBufferGetBytesPerRowOfPlane(p, n)};
}
void actorClose(void *ctx);
*/
import "C"

import (
	"fmt"
	"image"
	"unsafe"
)

type actorMovie struct {
	ctx           unsafe.Pointer
	width, height int
}

func init() {
	openMovie = func(path string, t Timeline) (movie, error) {
		name := C.CString(path)
		defer C.free(unsafe.Pointer(name))
		ctx := C.actorOpen(name, C.int(t.Width), C.int(t.Height), C.int(t.Count))
		if ctx == nil {
			return nil, fmt.Errorf("invalid HEVC alpha track, expected %dx%d and %d frames", t.Width, t.Height, t.Count)
		}
		return &actorMovie{ctx, t.Width, t.Height}, nil
	}
}

func (m *actorMovie) read(n int, dst []byte) error {
	if m.ctx == nil {
		return fmt.Errorf("closed HEVC stream")
	}
	p := C.actorRead(m.ctx, C.int(n))
	if p == nil {
		return fmt.Errorf("unable to decode HEVC alpha exposure %d", n)
	}
	defer C.actorRelease(p)
	// Use the exact same video-range conversion as WebP. Keep the native
	// planes locked only while Go is reading them. Cb and Cr are interleaved.
	w, h := m.width, m.height
	var frame image.NYCbCrA
	frame.Rect = image.Rect(0, 0, w, h)
	frame.SubsampleRatio = image.YCbCrSubsampleRatio420
	frame.Y, frame.YStride = plane(p, 0, h)
	frame.Cb, frame.CStride = plane(p, 1, h/2)
	frame.Cr = frame.Cb[1:]
	frame.A, frame.AStride = plane(p, 2, h)
	premultiply420(&frame, dst, 2)
	return nil
}

func (m *actorMovie) Close() error {
	if m.ctx != nil {
		C.actorClose(m.ctx)
		m.ctx = nil
	}
	return nil
}

func plane(p unsafe.Pointer, n C.size_t, rows int) ([]byte, int) {
	a := C.actorPlane(p, n)
	stride := int(a.stride)
	return unsafe.Slice((*byte)(unsafe.Pointer(a.data)), stride*rows), stride
}
