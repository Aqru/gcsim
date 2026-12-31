package klee

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

func (c *char) c1(delay int) {
	if c.Base.Cons < 1 {
		return
	}
	// 0.1 base change, + 0.08 every failure
	if c.Core.Rand.Float64() > c.c1Chance {
		// failed
		c.c1Chance += 0.08
		return
	}
	c.c1Chance = 0.1
	c.c1Atk()

	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Sparks'n'Splash (C1)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               1.2 * burst[c.TalentLvlBurst()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	// TODO: should center on target hit by attack that triggered c1
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 1.5), 0, delay, c.makeBadgeCB(badgeBurstKey))
}

// Being hit by mines decreases DEF by 23% for 10s. Hexerei: any hit of the Elemental Skill does.
func (c *char) c2(a info.AttackCB) {
	if c.Base.Cons < 2 {
		return
	}
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	e.AddDefMod(info.DefMod{
		Base:  modifier.NewBaseWithHitlag("kleec2", 10*60),
		Value: -0.233,
	})
}

// If Klee leaves the field during the duration of Sparks'n'Splash, her departure triggers an explosion that deals
// 555% of her ATK as AoE Pyro DMG.
// Hexerei: also triggers when Sparks'n'Splash ends. If Klee is on field, the DMG is increased by 100%.
func (c *char) c4(onField bool) {
	if c.Base.Cons < 4 {
		return
	}
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Sparkly Explosion (C4)",
		AttackTag:          attacks.AttackTagNone,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         50,
		Mult:               5.55,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	snap := c.Snapshot(&ai)
	if onField {
		snap.Stats[attributes.DmgP] += 1
	}
	c.Core.QueueAttackWithSnap(ai, snap, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), 0)
}
