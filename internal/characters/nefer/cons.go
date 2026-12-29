package nefer

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2VeilStacks = 5
	c2VeilDur    = 5 * 60
	c2VeilEM     = 200.0

	c4ShredKey      = "nefer-c4-shred"
	c4ShredDur      = 4.5 * 60
	c4ShredInterval = 0.3 * 60

	c6SecondHit = 0.85
	c6FinalMult = 1.2
	// when the attacks of Phantasm Performance end
	c6FinalHitmark = 106
)

// The Base DMG of Phantasm Performance's Lunar-Bloom is increased by 60% of Nefer's Elemental Mastery.
func (c *char) c1Mult() float64 {
	if c.Base.Cons < 1 {
		return 0
	}
	return 0.6
}

// The Elemental Skill gives 2 stacks of Veil of Falsehood.
func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 || c.Base.Ascension < 1 {
		return
	}
	c.addVeil()
	c.addVeil()
}

// While Nefer is on the field in the Shadow Dance state, Verdant Dew is gained 25% faster.
func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	c.Core.Player.AddVerdantDewGainMod(func() float64 {
		if !c.StatusIsActive(shadowDanceKey) {
			return 0
		}
		return 0.25
	})
}

// Opponents near Nefer in the Shadow Dance state have 20% less Dendro RES, for up to 4.5s after they leave or it ends.
func (c *char) c4Shred(src int) {
	if c.Base.Cons < 4 || src != c.danceSrc || !c.StatusIsActive(shadowDanceKey) {
		return
	}
	area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10)
	for _, e := range c.Core.Combat.EnemiesWithinArea(area, nil) {
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag(c4ShredKey, c4ShredDur),
			Ele:   attributes.Dendro,
			Value: -0.2,
		})
	}
	c.QueueCharTask(func() { c.c4Shred(src) }, c4ShredInterval)
}

// Moonsign: Ascendant Gleam: Nefer's Lunar-Bloom DMG is elevated by 15%.
func (c *char) c6Init() {
	if c.Base.Cons < 6 || !c.ascendantGleam {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() || atk.Info.AttackTag != attacks.AttackTagDirectLunarBloom {
			return
		}
		atk.Info.Elevation += 0.15
	}, "nefer-c6-elevation")
}

// When the attacks of Phantasm Performance end, there is one more instance of Lunar-Bloom DMG.
func (c *char) c6FinalHit(start int) {
	if c.Base.Cons < 6 {
		return
	}
	c.QueueCharTask(func() {
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 3.15}, 4.5)
		c.phantasmLunarBloom("Phantasm Performance (Shade C6)", c6FinalMult, 0, ap)
	}, start+c6FinalHitmark)
}
