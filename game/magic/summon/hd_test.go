package summon

import "testing"

func TestReportHold(t *testing.T) {
	personal := Summon{hd: true}
	report := Summon{hd: true, Counter: ShortStart, ReportedBy: "Freya"}
	for i := 1; i <= 3600; i++ {
		if report.Update() != SummonStateRunning || report.Counter != uint64(i+ShortStart) {
			t.Fatal("rival report closed or stopped animating", i)
		}
		if done := personal.Update() == SummonStateDone; done != (i > FinalTick) {
			t.Fatal("changed normal summoning duration", i)
		}
	}
}
