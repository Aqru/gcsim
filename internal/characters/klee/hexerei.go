package klee

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	badgeNormalKey = "klee-boom-badge-normal"
	badgeSkillKey  = "klee-boom-badge-skill"
	badgeBurstKey  = "klee-boom-badge-burst"
	badgeDuration  = 20 * 60

	c1AtkKey = "klee-c1-atk"
)

var (
	badgeKeys = []string{badgeNormalKey, badgeSkillKey, badgeBurstKey}
	// share of the original DMG that Boom-Boom Strike deals with 0/1/2/3 Boom Badges
	badgeMult = []float64{1, 1.15, 1.3, 1.5}
)

// Hexerei: Secret Rite needs at least 2 Hexerei characters in the party.
func (c *char) isSecretRite() bool {
	return c.IsHexerei && c.Core.Player.GetHexereiCount() >= 2
}

func (c *char) burstActive() bool {
	return c.Core.Status.Duration(burstKey) > 0
}

// Hexerei: Secret Rite
// When Klee deals DMG with Normal Attacks, Elemental Skills, or Elemental Bursts, she gains 1 Boom Badge that lasts 20s.
// Each type of attack can grant at most 1 Boom Badge this way, and each badge has its own independent timer.
func (c *char) makeBadgeCB(key string) info.AttackCBFunc {
	if !c.isSecretRite() {
		return nil
	}
	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		c.AddStatus(key, badgeDuration, true)
	}
}

// While Klee has 1/2/3 Boom Badges, Boom-Boom Strike deals 115%/130%/150% of its original DMG.
func (c *char) boomBadgeMult() float64 {
	n := 0
	for _, k := range badgeKeys {
		if c.StatusIsActive(k) {
			n++
		}
	}
	return badgeMult[n]
}

// Hexerei: Secret Rite
// During the duration of Sparks'n'Splash, her Normal Attack sequence does not reset.
func (c *char) ResetNormalCounter() {
	if c.isSecretRite() && c.burstActive() {
		return
	}
	c.Character.ResetNormalCounter()
}

// Hexerei: Secret Rite
// During the duration of Sparks'n'Splash, the third attack in the sequence consumes 1 Explosive Spark to unleash
// an additional attack equivalent to Boom-Boom Strike.
// C6: the first and second hits have a 40% chance to do the same.
//
// Decides at the start of the attack; the returned func fires the strike together with the normal attack.
func (c *char) boomBoomExtra() func(travel int) {
	if !c.isSecretRite() || !c.burstActive() || !c.hasSpark() {
		return nil
	}
	hit := c.NormalCounter
	if hit < normalHitNum-1 && (c.Base.Cons < 6 || c.Core.Rand.Float64() >= 0.4) {
		return nil
	}
	c.consumeSpark()

	return func(travel int) {
		ai := c.chargeAttackInfo()
		ai.Abil = fmt.Sprintf("Boom-Boom Strike (Normal %v)", hit)
		snap := c.Snapshot(&ai)
		c.applyBoomBoom(&ai, &snap)
		// TODO: the delay after the normal attack is not known, assumes the same travel time
		c.Core.QueueAttackWithSnap(
			ai,
			snap,
			combat.NewCircleHit(c.Core.Combat.Player(), c.Core.Combat.PrimaryTarget(), nil, 3),
			travel,
			c.makeA4CB(),
		)
	}
}

func (c *char) chargeAttackInfo() info.AttackInfo {
	return info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   180,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       charge[c.TalentLvlAttack()],
	}
}

// bonuses of a Charged Attack that uses an Explosive Spark
func (c *char) applyBoomBoom(ai *info.AttackInfo, snap *info.Snapshot) {
	snap.Stats[attributes.DmgP] += .50
	ai.Mult *= c.boomBadgeMult()
}

// Hexerei C1: for 12s after a spark is summoned, Klee's ATK is increased by 60%.
func (c *char) c1Atk() {
	if !c.IsHexerei {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.6
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c1AtkKey, 12*60),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return m
		},
	})
}
