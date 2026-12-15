package game

import "testing"

func TestDiscoveryOnScore(t *testing.T) {
	if DiscoveryTicks*2 != 850 {
		t.Fatal("the book must open at the end of the upward sweep")
	}
	for _, power := range []float64{0, 1. / 3, 2. / 3, 1} {
		peak := 0
		for tick := DiscoveryFade; tick < DiscoveryTicks; tick++ {
			if discoveryLight(tick, power) > discoveryLight(peak, power) {
				peak = tick
			}
		}
		if peak < DiscoveryPeak-1 || peak > DiscoveryPeak+1 {
			t.Fatal("laboratory peak moved off the brass accent", peak)
		}
	}
}

// Step the silent path for every possible skip, including the incoming
// map fade, the last frame and repeated presses during the transition.
func TestDiscoveryInterruption(t *testing.T) {
	for press := 0; press <= DiscoveryTicks; press++ {
		var s DiscoverySkip
		tick := 0
		for elapsed := 0; tick < DiscoveryTicks; elapsed++ {
			if elapsed >= DiscoveryTicks {
				t.Fatal("stalled at", press)
			}
			next := s.Advance(nil, tick, elapsed >= press)
			if next <= tick || next > DiscoveryTicks {
				t.Fatal("bad advance", press, tick, next)
			}
			if s.fromMap != (press < DiscoveryFade && elapsed >= press) {
				t.Fatal("flashed another view during opening fade", press)
			}
			if elapsed == press && press < DiscoveryTicks-DiscoveryBlend {
				if s.pose(next) != tick || next != DiscoveryTicks-DiscoveryBlend {
					t.Fatal("jumped poses or missed the crossfade", press)
				}
			} else if next != tick+1 {
				t.Fatal("late or repeated input changed timing", press, tick, next)
			}
			tick = next
		}
	}
}
