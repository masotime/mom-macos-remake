package settings

import (
	"image"
	"testing"
)

func TestSliderUsesLocalCoordinates(t *testing.T) {
	for _, rect := range []image.Rectangle{image.Rect(30, 52, 150, 61), image.Rect(168, 52, 288, 61), image.Rect(168, 50, 248, 58)} {
		if sliderValue(rect, -1) != 0 || sliderValue(rect, 0) != 0 || sliderValue(rect, rect.Dx()-1) != 1 || sliderValue(rect, rect.Dx()) != 1 {
			t.Errorf("slider does not cover full range in %v", rect)
		}
		knob := rect.Dx() / 2
		if value := sliderValue(rect, knob); value < .5 || value > .51 {
			t.Errorf("midpoint in %v = %g", rect, value)
		}
		slider := volumeSlider(rect, func(float64) { t.Error("hover changed volume") })
		slider.Inside(slider, knob, 1)
		slider.LeftClickRelease(slider)
		slider.Inside(slider, knob, 1)
	}
}
