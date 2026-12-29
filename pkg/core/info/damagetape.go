package info

// DamageTape observes every damage calculation against an enemy (genshin-lab patch damage-tape):
// with it a caller can price other stats on the same hits without another sim. It only reads. The core's
// tape is nil by default, and then the sim takes exactly the upstream path. It must not draw from the
// sim's RNG or change what it is given, so a sim with a tape deals the same damage as one without.
type DamageTape interface {
	// SpecialReaction is one Lunar or Stellar reaction hit made of several characters' contributions.
	// The Hit of the combined attack follows at once, unless the target is gone. mults are the shares by rank.
	SpecialReaction(contribs []TapeContrib, mults []float64)
	// Hit is one damage calculation: damage is what the enemy is about to take, cr is the crit rate
	// before the calculation clamped it to 0..1.
	Hit(atk *AttackEvent, cr, damage float64, isCrit bool)
}

// TapeContrib is one character's part of a special reaction hit, before ranking.
type TapeContrib struct {
	Event      *AttackEvent
	Level      int
	ReactBonus float64
	Mult       float64 // the attack's own multiplier
	Damage     float64 // as rolled, crit included
}
