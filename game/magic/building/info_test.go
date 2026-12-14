package building

import (
	"slices"
	"testing"
)

func TestTransitiveDependencies(t *testing.T) {
	info := make(BuildingInfos, 36)
	link := func(b, first, second Building) {
		info[info.GetBuildingIndex(b)] = BuildingInfo{
			BuildingDependency1: info.GetBuildingIndex(first),
			BuildingDependency2: info.GetBuildingIndex(second),
		}
	}
	// Two branches with a shared prerequisite. A circular dependency in
	// a mod must also terminate and never return the same entry twice.
	link(BuildingArmory, BuildingBarracks, BuildingSmithy)
	link(BuildingBarracks, BuildingBuildersHall, BuildingNone)
	link(BuildingSmithy, BuildingBuildersHall, BuildingNone)
	for _, cycle := range []bool{false, true} {
		if cycle {
			link(BuildingBuildersHall, BuildingArmory, BuildingNone)
		}
		got := info.TransitiveDependencies(BuildingArmory)
		want := []Building{BuildingArmory, BuildingBarracks, BuildingSmithy, BuildingBuildersHall}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("cycle %v: got %v, want %v", cycle, got, want)
		}
	}
}
