//go:build darwin && cgo

package inputmanager

/*
#cgo LDFLAGS: -framework AppKit
void installGameClickMonitor(void);
int readGameClick(int event, double *x, double *y, double *w, double *h);
*/
import "C"

import (
    "math"

    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/scale"
)

func init() {
    C.installGameClickMonitor()
    clickPosition = func(event clickEvent) (int, int, bool) {
        var x, y, w, h C.double
        if C.readGameClick(C.int(event), &x, &y, &w, &h) == 0 {
            return 0, 0, false
        }
        width, height := scale.Scale2(float64(data.ScreenWidth), float64(data.ScreenHeight))
        if scale.HD { width, height = scale.HDWidth, scale.HDHeight }
        // AppKit reports points. Ebitengine fits the logical picture centrally,
        // leaving letterbox bars if the window aspect ratio differs.
        factor := math.Min(float64(w)/width, float64(h)/height)
        px := (float64(x)-float64(w)/2)/factor + width/2
        py := (float64(y)-float64(h)/2)/factor + height/2
        return int(math.Floor(px)), int(math.Floor(py)), true
    }
}
