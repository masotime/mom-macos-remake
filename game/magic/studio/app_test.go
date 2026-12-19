package studio

import (
	"bytes"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestRangedWaitsForFirstDraw(t *testing.T) {
	a, err := New(&lbx.LbxCache{}, Combat)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if !a.stage.take.rangedAttack() {
		t.Fatal("expected a ranged rehearsal")
	}
	// Simulate multiple updates before the first draw. An audio device is
	// unnecessary for checking the point where the player may start.
	a.started, a.awaitingShot = true, true
	step := func() {
		if err := a.handle(input{}); err != nil {
			t.Fatal(err)
		}
	}
	for range 24 {
		step()
	}
	if a.tick != 0 || !a.awaitingShot {
		t.Fatal("advanced off screen")
	}
	a.panelRevision = a.stage.revision
	step()
	step()
	if a.tick != 1 || a.awaitingShot {
		t.Fatal("did not play after first draw")
	}
}

type rig struct {
	*App
	t *testing.T
}

func viewer(t *testing.T, s Scene) rig {
	cache := &lbx.LbxCache{}
	if s != Combat {
		cache = classic(t)
	}
	a, e := New(cache, s)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(a.Close)
	d := rig{a, t}
	d.send(input{})
	return d
}

func (d rig) send(in input) {
	d.t.Helper()
	if err := d.handle(in); err != nil {
		d.t.Fatal(err)
	}
}

func (d rig) click(x, y int) {
	d.t.Helper()
	d.send(input{pointer: image.Pt(x, y), click: true, down: true})
}
func (d rig) pickName(x, y int, name string) {
	d.t.Helper()
	d.click(x, y)
	if d.menu == nil {
		d.t.Fatal("no list at", x, y)
	}
	d.send(input{text: name})
	if len(d.menu.matches) == 0 {
		d.t.Fatal("no match for", name)
	}
	d.send(input{enter: true})
	if d.menu != nil {
		d.t.Fatal("list still open")
	}
}

func TestSelectionAndTiming(t *testing.T) {
	d := viewer(t, Discovery)
	checkLayout(t, d.App)
	d.click(2330, 1130) // reveal button
	if d.playing || d.tick != game.DiscoveryTicks+43 {
		t.Fatal("reveal", d.tick)
	}
	d.pickName(2210, 193, "Ariel")
	d.pickName(2210, 330, "from books")
	d.pickName(2210, 470, "Chaos")
	d.pickName(2210, 610, "very rare")
	a := d.stage.take
	if a.Spell.Magic != data.ChaosMagic || a.Spell.Rarity != spellbook.SpellRarityVeryRare ||
		a.Wizard != data.WizardAriel || d.stage.familiar != data.LifeMagic || d.tick != game.DiscoveryTicks+43 || d.playing {
		t.Fatal("changed the wrong option", a.Spell.Name, d.tick)
	}
	d.click(2490, 746) // cycle remains in the selected rarity band
	b := d.stage.take.Spell
	if b.Name == a.Spell.Name || b.Magic != a.Spell.Magic || b.Rarity != a.Spell.Rarity {
		t.Fatal("band")
	}
	d.pickName(2200, 740, "summoning circle")
	if d.stage.take.Spell.Magic != data.ArcaneMagic {
		t.Fatal("jump between realms")
	}
	d.pickName(2200, 880, "lair")
	if d.stage.book.Turns() != 0 || d.tick != game.DiscoveryTicks+43 {
		t.Fatal("treasure preview")
	}
	d.click(994, 57)
	if d.stage.take.Scene != Outpost || d.tick != 182 {
		t.Fatal("paused on an empty scene")
	}
	checkLayout(t, d.App)
	d.pickName(2170, 206, "Draconian")
	d.pickName(2170, 330, "Myrror")
	d.pickName(2170, 464, "purple")
	if d.stage.town.Race != data.RaceDraconian || d.stage.town.Plane != data.PlaneMyrror || d.stage.town.GetBanner() != data.BannerPurple {
		t.Fatal("wrong settlers")
	}
	d.click(720, 55)
	if d.stage.take.Scene != Discovery || !d.stage.take.Treasure || d.tick != 69 {
		t.Fatal("lost previous choices")
	}
}

func TestFoundingTerrainPicker(t *testing.T) {
	d := viewer(t, Outpost)
	checkLayout(t, d.App)
	d.click(2030, 915) // Plant flag
	if d.playing || d.tick != 182 || d.stage.take.Terrain != terrain.Grass {
		t.Fatal("default site", d.tick, d.stage.take.Terrain)
	}
	d.pickName(2180, 606, "volcano")
	d.pickName(2180, 330, "Myrror")
	if d.stage.take.Terrain != terrain.Volcano || d.stage.town.Plane != data.PlaneMyrror {
		t.Fatal("lost the chosen terrain when moving planes")
	}
	seen := make(map[terrain.TerrainType]bool)
	for range 9 {
		seen[d.stage.take.Terrain] = true
		d.click(2490, 606)
		if d.playing || d.tick != 182 || d.stage.phase(d.tick) != "Plant flag" || d.stage.take.View.Terrain != "meadow" {
			t.Fatal("changing the site moved the timeline or changed combat terrain")
		}
	}
	if len(seen) != 9 || d.stage.take.Terrain != terrain.Volcano {
		t.Fatal("terrain cycle", seen)
	}
	d.click(720, 55)
	d.click(994, 57)
	if d.stage.take.Terrain != terrain.Volcano || d.stage.take.Plane != data.PlaneMyrror {
		t.Fatal("lost the site on returning to founding")
	}
}

func TestRosterPicker(t *testing.T) {
	d := viewer(t, Combat)
	d.click(400, 720) // pause
	d.click(2200, 200)
	d.send(input{text: "does not exist", enter: true})
	if d.menu == nil || len(d.menu.matches) != 0 {
		t.Fatal("empty result should stay open")
	}
	d.send(input{cancel: true})
	if d.menu != nil || d.playing {
		t.Fatal("cancel")
	}
	d.pickName(2200, 200, "high men spearmen")
	if !d.stage.take.Actor.Equals(units.HighMenSpearmen) || d.stage.take.View.Motion == combat.Shoot {
		t.Fatal("unsupported action", d.stage.take.Actor.Race, d.stage.take.Actor.Name, d.stage.take.View.Motion)
	}
	d.pickName(2200, 330, "longbowmen")
	d.send(input{swap: true})
	if !d.stage.take.Actor.Equals(units.Longbowmen) || !d.stage.take.Target.Equals(units.HighMenSpearmen) ||
		d.stage.take.Banner != data.BannerRed {
		t.Fatal("swap")
	}
	d.pickName(2090, 735, "2 of")
	d.pickName(2375, 735, "sea")
	if d.stage.take.View.Figures != 2 || d.stage.take.View.Terrain != "sea" {
		t.Fatal("compact picker")
	}
	d.click(2200, 200)
	d.click(2514, list.Max.Y-1)
	d.send(input{pointer: image.Pt(2514, list.Max.Y-1)})
	p := d.menu
	if p.first != len(p.matches)-visible || p.cur < p.first {
		t.Fatal("scroll to end", p.first, p.cur)
	}
	d.click(2200, list.Max.Y-12)
	if !d.stage.take.Actor.Equals(units.AllUnits[len(units.AllUnits)-1]) {
		t.Fatal("last unit")
	}
	d.click(2200, 330)
	d.send(input{home: true})
	d.send(input{vertical: 1, enter: true})
	if !d.stage.take.Target.Equals(units.AllUnits[1]) {
		t.Fatal("keyboard pick")
	}
}

func TestTransport(t *testing.T) {
	d := viewer(t, Combat)
	d.click(40, 1300)
	d.send(input{down: true, pointer: image.Pt(960, 1280)})
	if d.playing || !d.scrubbing || d.tick != 36 {
		t.Fatal("scrub", d.tick)
	}
	d.send(input{pointer: image.Pt(2600, 1388)})
	if !d.playing || d.scrubbing || d.tick != 71 {
		t.Fatal("release")
	}
	d.send(input{})
	if d.tick != 0 {
		t.Fatal("wrap")
	}
	d.send(input{loop: true})
	d.send(input{end: true})
	d.send(input{step: -1})
	d.send(input{space: true})
	d.send(input{})
	d.send(input{})
	if d.tick != 71 || d.playing {
		t.Fatal("one-shot")
	}
	d.send(input{replay: true})
	d.send(input{speed: true})
	d.send(input{})
	if d.tick != 0 {
		t.Fatal("half speed")
	}
	d.send(input{})
	if d.tick != 1 {
		t.Fatal("halved frame advance")
	}
	d.send(input{focus: true})
	d.click(2205, 191)
	if !d.focus || d.playing || d.menu != nil {
		t.Fatal("invisible click target")
	}
	d.send(input{cancel: true})
	if d.focus {
		t.Fatal("escape focus")
	}
	d.send(input{step: -1})
	d.send(input{step: -1})
	if d.tick != 0 {
		t.Fatal("rewind")
	}
}

func TestFrameStopsAndLayout(t *testing.T) {
	d := viewer(t, Combat)
	for m := combat.Rest; m <= combat.Rotate; m++ {
		a := d.stage.take
		a.View.Motion = m
		if err := d.Inspect(a, 0); err != nil {
			t.Fatal(err)
		}
		checkLayout(t, d.App)
	}
	for i := 0; i < game.FoundingTicks; i++ {
		if !game.FoundingDetail(i).In(image.Rect(0, 0, 320, 200)) {
			t.Fatal(i)
		}
	}
}

func checkLayout(t *testing.T, a *App) {
	t.Helper()
	for _, m := range a.stage.marks {
		if m.tick < 0 || m.tick >= a.stage.length || a.stage.phase(m.tick) != m.name {
			t.Fatal(m)
		}
	}
	for i, c := range a.ui {
		if c.box.Empty() || !c.box.In(image.Rect(0, 0, 2560, 1440)) || c.box.Overlaps(picture) || c.box.Overlaps(trackbar) {
			t.Fatal("bounds", c)
		}
		for _, other := range a.ui[:i] {
			if c.box.Overlaps(other.box) {
				t.Fatal("overlap", c, other)
			}
		}
	}
}

func TestFullMusic(t *testing.T) {
	d := viewer(t, Discovery)
	d.seek(game.DiscoveryTicks + 43)
	d.playing = false
	quick := d.stage.Duration()
	short, err := d.stage.Soundtrack()
	if err != nil {
		t.Fatal(err)
	}
	d.click(1360, 50)
	checkLayout(t, d.App)
	duration := d.stage.Duration()
	if !d.stage.take.FullMusic || duration <= quick || d.tick != game.DiscoveryTicks+43 || d.playing {
		t.Fatal("extending changed the animation", d.tick, duration)
	}
	long, err := d.stage.Soundtrack()
	if err != nil || len(long) != duration*frameBytes || silent(long[quick*frameBytes:]) {
		t.Fatal("no music beyond the first loop", err, len(long))
	}
	if !bytes.Equal(short[:(quick-10)*frameBytes], long[:(quick-10)*frameBytes]) {
		t.Fatal("opening cue moved when extending playback")
	}
	d.pickName(2200, 880, "lair")
	if d.stage.Duration() != duration || d.stage.book.Turns() != 0 ||
		d.stage.bookTick(game.DiscoveryTicks+43) != 43 ||
		d.stage.bookTick(duration/2) != d.stage.book.Duration()-18 ||
		d.stage.bookTick(duration-1) != d.stage.book.Duration()-1 {
		t.Fatal("treasure should hold decoded text then finish the fade")
	}
	d.send(input{end: true})
	d.send(input{full: true})
	if d.stage.take.FullMusic || d.stage.phase(d.tick) != "Inscription" || d.tick >= d.stage.Duration()-16 {
		t.Fatal("shortening landed on the blackout")
	}
	d.click(994, 57)
	d.send(input{full: true})
	sound, err := d.stage.Soundtrack()
	if err != nil || d.stage.Duration() <= game.FoundingTicks || silent(sound[game.FoundingTicks*frameBytes:]) {
		t.Fatal("founding score lost its ending", err)
	}
	d.send(input{full: true})
	if d.stage.Duration() != game.FoundingTicks {
		t.Fatal("founding loop not restored")
	}
}

func TestSkipToBook(t *testing.T) {
	for _, treasure := range []bool{false, true} {
		d := viewer(t, Discovery)
		take := d.stage.take
		take.Treasure = treasure
		if err := d.Inspect(take, 90); err != nil {
			t.Fatal(err)
		}
		d.send(input{mute: true})
		d.send(input{space: true})
		if treasure {
			d.click(1700, 50)
		} else {
			d.send(input{focus: true})
			d.send(input{enter: true})
		}
		if !d.playing || d.tick != game.DiscoveryTicks-game.DiscoveryBlend {
			t.Fatal("skip did not begin at the crossfade", d.tick)
		}
		for range game.DiscoveryBlend {
			d.send(input{enter: true})
		}
		if d.tick != game.DiscoveryTicks || d.stage.phase(d.tick) != "Runes" || d.canSkip() {
			t.Fatal("failed to land on the book", d.tick)
		}
		d.send(input{enter: true})
		if d.tick != game.DiscoveryTicks+1 {
			t.Fatal("second input restarted the reveal")
		}
		if (d.stage.book.Turns() == 0) != treasure {
			t.Fatal("skip changed the destination")
		}
		d.send(input{replay: true})
		if !d.playing || d.tick != 0 || d.skip != (game.DiscoverySkip{}) {
			t.Fatal("replay did not reset skip")
		}
		d.send(input{space: true})
		d.send(input{enter: true})
		if d.playing || d.tick != game.DiscoveryTicks {
			t.Fatal("paused jump should inspect the opening page")
		}
		d.send(input{replay: true})
		d.send(input{speed: true})
		d.send(input{enter: true})
		for range 2 * game.DiscoveryBlend {
			d.send(input{})
		}
		if d.tick != game.DiscoveryTicks {
			t.Fatal("half speed", d.tick)
		}
	}
}

func TestScoreChapters(t *testing.T) {
	d := viewer(t, Discovery)
	for tick, want := range map[int]string{
		69: "Laboratory", 314: "Laboratory", 315: "Crescendo",
		424: "Crescendo", 425: "Runes", 455: "Revelation", 492: "Inscription",
		521: "Page turn 1", 543: "Page turn 2", 565: "Research",
	} {
		if got := d.stage.phase(tick); got != want {
			t.Errorf("frame %d shows %q, expected %q", tick, got, want)
		}
	}
}
