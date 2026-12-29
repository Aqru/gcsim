package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1Key = "mitya-a1"
	a4Key = "mitya-a4"
)

func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}

	m := make([]float64, attributes.EndStatType)

	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a1Key, -1),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				if c.core != coreSteady {
					return nil
				}
				m[attributes.EM] = 30 * float64(c.beacons)
				return m
			},
		})
	}
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}

	c.a4Buff = make([]float64, attributes.EndStatType)
}

func (c *char) a4OnBeacon() {
	if c.Base.Ascension < 4 {
		return
	}

	if !c.StatModIsActive(a4Key) {
		c.a4Stacks = 0
	}
	c.a4Stacks = min(c.a4Stacks+1, 4)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(a4Key, 15*60),
		AffectedStat: attributes.CR,
		Amount: func() []float64 {
			c.a4Buff[attributes.CR] = 0.05 * float64(c.a4Stacks)
			return c.a4Buff
		},
	})
}
