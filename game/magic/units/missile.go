package units

// Missile selects both halves of a ranged attack's presentation. The
// damage group and realm govern combat rules and do not identify the shot.
type Missile uint8

const (
	NoMissile Missile = iota
	Rock
	Arrow
	SlingStone
	Lightning
	Fireball
	Illusion
	DeathBolt
	IceBolt
	HolyStar
	DarkElfBolt
	Shimmer
)

// Each Classic flight occupies eight directions in CMBMAGIC. Lightning
// really does start at zero. Sprite and nature bolts share Shimmer. The
// unused cannon effect is distinct from the steam cannon's ordinary rock.
var missiles = [...]struct {
	name         string
	first, sound int
}{
	NoMissile:   {"", -1, -1},
	Rock:        {"Boulder", 32, 15},
	Arrow:       {"Arrow", 8, 17},
	SlingStone:  {"Sling stone", 40, 18},
	Lightning:   {"Lightning", 0, 19},
	Fireball:    {"Fireball", 16, 20},
	Illusion:    {"Illusion", 24, 21},
	DeathBolt:   {"Death bolt", 48, 22},
	IceBolt:     {"Ice bolt", 56, 23},
	HolyStar:    {"Holy star", 72, 24},
	DarkElfBolt: {"Dark elf bolt", 80, 25},
	Shimmer:     {"Shimmer", 88, 26},
}

func (m Missile) String() string  { return missiles[m].name }
func (m Missile) SoundIndex() int { return missiles[m].sound }
func (m Missile) SpriteIndex(facing Facing) int {
	if m == NoMissile || facing < FacingUp || facing > FacingUpLeft {
		return -1
	}
	return missiles[m].first + int(facing)
}
