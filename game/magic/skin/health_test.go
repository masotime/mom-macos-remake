package skin

import "testing"

func TestHealthScale(t *testing.T) {
	red, mid, green := HealthColor(0, 100), HealthColor(50, 100), HealthColor(100, 100)
	if red.R < 235 || red.G > 60 || mid.R < 235 || mid.G < 220 || green.G < 235 || green.R > 60 {
		t.Fatalf("indistinct endpoints %v %v %v", red, mid, green)
	}
	previous := red
	for hp := 1; hp <= 100; hp++ {
		c := HealthColor(hp, 100)
		if c.R > previous.R || c.G < previous.G || c == previous {
			t.Fatal(hp, c)
		}
		previous = c
	}
	if HealthColor(-1, 0) != red || HealthColor(10, 4) != green || HealthWidth(17, 1, 180) != 2 || HealthWidth(40, 15, 20) != 30 || HealthWidth(40, 90, 20) != 40 || HealthWidth(40, 0, 0) != 0 {
		t.Fatal("health limits")
	}
}
