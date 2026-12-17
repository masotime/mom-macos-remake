package artifact

import "github.com/kazzmir/master-of-magic/game/magic/data"

// Attack identifies the stat or attack flags to which a hero's item applies.
// Melee and thrown attacks use separate slots in the battle calculation.
type Attack int

const (
	Melee Attack = iota
	Missile
	MagicShot
	Thrown
	OtherRanged
	Breath
	Gaze
)

func (a *Artifact) Supports(attack Attack) bool {
	if a == nil {
		return false
	}
	switch a.Type {
	case ArtifactTypeMisc:
		return true
	case ArtifactTypeSword, ArtifactTypeMace:
		return attack == Melee
	case ArtifactTypeAxe:
		return attack == Melee || attack == Thrown
	case ArtifactTypeBow:
		return attack == Missile
	case ArtifactTypeWand, ArtifactTypeStaff:
		return attack == MagicShot
	}
	return false
}

func (a *Artifact) StrengthFor(attack Attack) int {
	if !a.Supports(attack) {
		return 0
	}
	n := addPowers(PowerTypeAttack, a.Powers)
	if a.HasItemAbility(data.ItemAbilityFlaming) {
		n += 3
	}
	if (attack == Melee || attack == Thrown && a.Type == ArtifactTypeAxe) && a.HasItemAbility(data.ItemAbilityGiantStrength) {
		n++
	}
	return n
}

func (a *Artifact) AccuracyFor(attack Attack) int {
	if !a.Supports(attack) {
		return 0
	}
	return 10 * a.ToHitBonus()
}

func Accuracy(items []*Artifact, attack Attack) int {
	bonus := 0
	for _, a := range items {
		bonus += a.AccuracyFor(attack)
	}
	return bonus
}
