//go:build darwin && !ios && cgo

package intro

/*
#cgo LDFLAGS: -framework AVFoundation -framework CoreMedia -framework CoreVideo -framework Accelerate -framework Foundation
#include <stdlib.h>
void *openingReader(const char *path, int width, int height, int count, int fps);
int openingRead(void *reader, unsigned char *pixels, int width, int height, int n, int fps);
void openingClose(void *reader);
*/
import "C"

import (
	"errors"
	"unsafe"
)

type appleMovie struct {
	reader             unsafe.Pointer
	width, height, fps int
}

func init() {
	openPicture = newAppleMovie
}

func newAppleMovie(path string, width, height, count, fps int) (decoder, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	r := C.openingReader(cpath, C.int(width), C.int(height), C.int(count), C.int(fps))
	if r == nil {
		return nil, errors.New("AVFoundation could not open the expected silent picture track")
	}
	return &appleMovie{r, width, height, fps}, nil
}

func (p *appleMovie) read(dst []byte, n int) bool {
	if p.reader == nil || len(dst) != 4*p.width*p.height {
		return false
	}
	return C.openingRead(p.reader, (*C.uchar)(unsafe.Pointer(&dst[0])),
		C.int(p.width), C.int(p.height), C.int(n), C.int(p.fps)) != 0
}

func (p *appleMovie) close() {
	if p.reader != nil {
		C.openingClose(p.reader)
		p.reader = nil
	}
}
