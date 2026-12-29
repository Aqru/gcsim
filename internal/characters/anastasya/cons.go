package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c2Key      = "anastasya-c2"
	c2LoveKey  = c2Key + "-love"
	c2HonorKey = c2Key + "-honor"
	c6Key      = "anastasya-c6"
	c6ICDKey   = c6Key + "-icd"
	// one use of the C6 attack left
	c6LoveReadyKey  = c6Key + "-love-ready"
	c6HonorReadyKey = c6Key + "-honor-ready"
	// elevation
	c6LoveKey  = c6Key + "-love"
	c6HonorKey = c6Key + "-honor"
	c6Dur      = 30 * 60
)

// Must be called after a1Init. Replaces the buff from a1
func (c *char) c1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	if c.Base.Cons < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m2 := make([]float64, attributes.EndStatType)
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base: modifier.NewBase(a1Key+"-buff", -1),
			Amount: func() []float64 {
				if !c.StatusIsActive(a1Key) {
					return nil
				}

				if c.c6A1Override && char.Index() == c.Index() {
					return c.c6A1OverrideBuffs(m, m2)
				}

				c.c1BaseBuff(char, m)
				if c.a1IsShared(char) {
					return m
				}

				unsealed := len(c.Core.Player.Chars()) - c.a1SealedCount()
				for _, ch := range c.Core.Player.Chars() {
					if char.Index() == ch.Index() {
						continue
					}
					if !c.a1IsShared(ch) {
						continue
					}
					mult := 1.0 / float64(unsealed)
					if ch.Index() == c.Index() {
						mult *= 3.0
					}
					c.c1BaseBuff(ch, m2)
					for _, i := range []attributes.Stat{attributes.CD, attributes.ATKP, attributes.EM} {
						m[i] += m2[i] * mult
					}
				}

				return m
			},
		})
	}
}

func (c *char) c1BaseBuff(char *character.CharWrapper, buff []float64) {
	mult := 1 + c.c4a1Bonus()
	buff[attributes.CD] = 0.12 * mult
	buff[attributes.ATKP] = 0
	buff[attributes.EM] = 0

	if char.Base.Element == attributes.Cryo {
		buff[attributes.ATKP] = 0.15 * mult
	} else {
		buff[attributes.EM] = 60 * mult
	}
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 0.5
	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(c2LoveKey+"-buff", -1),
			Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
				if !atk.Info.AttackTag.IsStellarDirect() {
					return nil
				}
				if !c.StatusIsActive(c2LoveKey) {
					return nil
				}
				return m
			},
		})
	}

	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)

		// don't apply elevation to the reaction attack, since the subcomponent contributor attacks each got elevation applied already
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}

		atk.Info.Elevation += 0.05
	}, c2Key)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}

		atk.Info.Elevation += 0.05
		if c.StatusIsActive(c2LoveKey) {
			atk.Snapshot.Stats[attributes.CD] += m[attributes.CD]
		}
	}, c2Key)
}

func (c *char) c2OnSkillLove() {
	if c.Base.Cons < 2 {
		return
	}
	c.AddStatus(c2LoveKey, 30*60, true)
}

func (c *char) c2OnSkillHonor() {
	if c.Base.Cons < 2 {
		return
	}
	c.AddStatus(c2HonorKey, 15*60, true)
}

func (c *char) c2MultBonus() float64 {
	if c.Base.Cons < 2 {
		return 0
	}
	if c.StatusIsActive(c2HonorKey) {
		return 0.3
	}
	return 0
}

func (c *char) c4a1Bonus() float64 {
	if c.Base.Cons < 4 {
		return 0
	}
	return 0.3
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) != c.Index() || !c.StatusIsActive(c6LoveReadyKey) {
			return
		}
		c.DeleteStatus(c6LoveReadyKey)
		c.queueTriumph("Triumph (C6)", 2, c.Core.Combat.PrimaryTarget, skillTriumphHitmark)
	}, c6Key)

	c.Core.Events.Subscribe(event.OnApplyAttack, func(args ...any) {
		atk := args[0].(*info.AttackEvent)

		// don't apply elevation to the reaction attack, since the subcomponent contributor attacks each got elevation applied already
		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}

		atk.Info.Elevation += c.c6Elevation(atk.Info.ActorIndex)
	}, c6Key)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}

		atk.Info.Elevation += c.c6Elevation(atk.Info.ActorIndex)
	}, c6Key)
}

func (c *char) c6Elevation(idx int) float64 {
	switch {
	case c.StatusIsActive(c6LoveKey):
		return 0.1
	case c.StatusIsActive(c6HonorKey) && idx == c.Index():
		return 0.2
	default:
		return 0
	}
}

func (c *char) c6OnSkill(blessing blessingState) {
	if c.Base.Cons < 6 || c.StatusIsActive(c6ICDKey) {
		return
	}
	c.AddStatus(c6ICDKey, 15*60, true)
	for _, key := range []string{c6LoveReadyKey, c6HonorReadyKey, c6LoveKey, c6HonorKey} {
		c.DeleteStatus(key)
	}
	if blessing == love {
		c.AddStatus(c6LoveReadyKey, c6Dur, true)
		c.AddStatus(c6LoveKey, c6Dur, true)
		return
	}
	c.AddStatus(c6HonorReadyKey, c6Dur, true)
	c.AddStatus(c6HonorKey, c6Dur, true)
}

// c6HonorEnd drops the free Doom: it's gone once a seal is broken or the Blessing of Honor ends
func (c *char) c6HonorEnd() {
	c.DeleteStatus(c6HonorReadyKey)
}

func (c *char) c6HonorIsReady() bool {
	return c.getBlessing() == honor && c.StatusIsActive(c6HonorReadyKey)
}

func (c *char) c6A1OverrideBuffs(m, m2 []float64) []float64 {
	c.c1BaseBuff(c.CharWrapper, m)
	for _, ch := range c.Core.Player.Chars() {
		if c.Index() == ch.Index() {
			continue
		}
		c.c1BaseBuff(ch, m2)
		for _, i := range []attributes.Stat{attributes.CD, attributes.ATKP, attributes.EM} {
			m[i] += m2[i]
		}
	}

	return m
}

func (c *char) c6Skill() action.Info {
	c.c6HonorEnd()
	c.queueDoom("Doom 3 (C6)", 2, 2.5)
	return c.doomInfo(2)
}
