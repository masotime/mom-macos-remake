package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"testing"
)

func TestReportPaging(t *testing.T) {
	for count, want := range map[int]int{0: 1, 1: 1, 11: 1, 12: 2, 22: 2, 37: 4, 126: 12} {
		if reportPages(count) != want {
			t.Errorf("%d lines: %d pages", count, reportPages(count))
		}
	}
	for _, tt := range []struct {
		from, pages int
		in          reportInput
		to          int
		close       bool
	}{
		{0, 4, reportInput{click: true, point: reportNext.Min}, 1, false},
		{1, 4, reportInput{click: true, point: reportBack.Min}, 0, false},
		{0, 4, reportInput{back: true}, 0, false},
		{2, 4, reportInput{forward: true}, 3, false},
		{3, 4, reportInput{forward: true}, 3, false},
		{0, 4, reportInput{accept: true}, 1, false},
		{3, 4, reportInput{accept: true}, 3, true},
		{2, 4, reportInput{click: true, point: reportClose.Min}, 2, true},
		{1, 4, reportInput{close: true}, 1, true},
		{0, 1, reportInput{click: true, point: reportBack.Min}, 0, true},
	} {
		got, done := advanceReport(tt.from, tt.pages, tt.in)
		if got != tt.to || done != tt.close {
			t.Errorf("%+v returned %d, done %t", tt, got, done)
		}
	}
}

func TestCancelledNotice(t *testing.T) {
	g := &Game{}
	g.PushDrawer(func(*ebiten.Image) {})
	g.hdReport(func() error { return coroutine.CoroutineCancelled }, "Title", "")
	if len(g.Drawers) != 1 || g.Counter != 0 {
		t.Fatal("cancelled notice failed to restore the previous view")
	}
}
