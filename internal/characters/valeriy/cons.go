package valeriy

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key       = "valeriy-c1"
	c1ICDKey    = "valeriy-c1-icd"
	c2Key       = "valeriy-c2"
	c2MaxExcess = 20
	c6Key       = "valeriy-c6"
)

// The first skill after entering combat gives 150% more momentum. A sim is one combat.
func (c *char) c1SkillMult() float64 {
	if c.Base.Cons < 1 || c.c1Used {
		return 1
	}
	c.c1Used = true
	return 2.5
}

func (c *char) c1OnMortar(momentum float64) {
	if c.Base.Cons < 1 || c.StatusIsActive(c1ICDKey) {
		return
	}
	c.AddStatus(c1ICDKey, 15*60, true)
	c.AddEnergy(c1Key, min(6+(momentum-momentumMortar)/10*1.5, 15))
}

func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 100
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2Key, 18*60),
			AffectedStat: attributes.EM,
			Amount:       func() []float64 { return m },
		})
	}
}

// c2OnExcess turns momentum over the limit into HP of the current shield
func (c *char) c2OnExcess(excess float64) {
	s := c.skillShield
	if c.Base.Cons < 2 || excess <= 0 || s == nil || s.HP <= 0 || s.Expires <= c.Core.F {
		return
	}
	excess = min(excess, c2MaxExcess-s.excess)
	s.excess += excess
	s.HP += excess * 0.08 * c.TotalAtk()
}

func (c *char) c4Mult() float64 {
	if c.Base.Cons < 4 {
		return 1
	}
	return 1.3
}

func (c *char) c4Limit() float64 {
	if c.Base.Cons < 4 {
		return 0
	}
	return 30
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	dmg := make([]float64, attributes.EndStatType)
	dmg[attributes.DmgP] = 1
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(c6Key+"-cannon", -1),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if !slices.Contains(atk.Info.AdditionalTags, attacks.AttackTagValeriyCannon) {
				return nil
			}
			return dmg
		},
	})

	crit := make([]float64, attributes.EndStatType)
	crit[attributes.CR] = 0.1
	critSSC := make([]float64, attributes.EndStatType)
	critSSC[attributes.CR] = 0.1
	critSSC[attributes.CD] = 0.4
	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(c6Key, -1),
			Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
				e, ok := t.(*enemy.Enemy)
				if !ok || atk.Info.Element != attributes.Electro || !e.StatusIsActive(c6Key) {
					return nil
				}
				if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
					return critSSC
				}
				return crit
			},
		})
	}

	// attack mods don't reach the contributions to Lunar-Charged
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok || !e.StatusIsActive(c6Key) {
			return
		}
		ae := args[1].(*info.AttackEvent)
		if ae.Info.AttackTag == attacks.AttackTagReactionLunarCharge {
			ae.Snapshot.Stats[attributes.CR] += 0.1
		}
	}, c6Key+"-reaction")
}

func (c *char) c6CB(a info.AttackCB) {
	if c.Base.Cons < 6 {
		return
	}
	if e, ok := a.Target.(*enemy.Enemy); ok {
		e.AddStatus(c6Key, 7*60, true)
	}
}
