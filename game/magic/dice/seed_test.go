package dice

import "testing"

func TestBattleSeed(t *testing.T) {
	s := Seed(10039)
	for i, want := range []int{189, 160, 0, 470, 466, 1, 74} {
		if got := s.IntN(512); got != want {
			t.Fatalf("roll %d was %d", i, got)
		}
	}
	if s != 0x524012ed {
		t.Fatal(s)
	}
	s = 0
	if s.IntN(100) != 0 || s != 12478 {
		t.Fatal("zero state")
	}
}
