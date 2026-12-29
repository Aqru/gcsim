package danica

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1Key      = "danica-a1"
	a1Interval = 0.3 * 60
	a1Dur      = 1 * 60
	a4Key      = "danica-a4"
)

func (c *char) a1Tick(src int) {
	if c.Base.Ascension < 1 || c.anchorSrc != src || !c.anchorActive() {
		return
	}

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 10)
	for _, t := range c.Core.Combat.EnemiesWithinArea(ap, nil) {
		e, ok := t.(*enemy.Enemy)
		if !ok {
			continue
		}
		electro := -0.15
		if c.getRadiance() == radianceStellarConduct {
			electro = -0.3
			e.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag(a1Key+"-cryo", a1Dur),
				Ele:   attributes.Cryo,
				Value: -0.3,
			})
		}
		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag(a1Key+"-electro", a1Dur),
			Ele:   attributes.Electro,
			Value: electro,
		})
	}

	c.QueueCharTask(func() { c.a1Tick(src) }, a1Interval)
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	atk := make([]float64, attributes.EndStatType)
	atk[attributes.ATKP] = 0.2
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a4Key+"-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.form != formGuard {
				return nil
			}
			return atk
		},
	})

	spd := make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a4Key+"-atkspd", -1),
		AffectedStat: attributes.AtkSpd,
		Amount: func() []float64 {
			if c.form != formCleaner || c.a4Stacks == 0 {
				return nil
			}
			spd[attributes.AtkSpd] = 0.2 * float64(c.a4Stacks)
			return spd
		},
	})
}
