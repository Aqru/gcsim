package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	a1Key       = "anastasya-a1"
	a1SealedKey = "anastasya-a1-sealed"
)

func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	baseBuff := 0.12
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base: modifier.NewBase(a1Key+"-buff", -1),
			Amount: func() []float64 {
				if !c.StatusIsActive(a1Key) {
					return nil
				}
				if c.a1IsShared(char) {
					return nil
				}

				sealed := c.a1SealedCount()
				unsealed := len(c.Core.Player.Chars()) - sealed

				m[attributes.CD] = baseBuff + baseBuff*float64(sealed)/float64(unsealed)

				return m
			},
		})
	}
}

func (c *char) a1OnUnseal(char *character.CharWrapper) {
	if c.Base.Ascension < 1 {
		return
	}
	char.AddStatus(a1SealedKey, accoladeAfterSeal, true)
}

// a1IsShared reports whether char's accolades are split among the others: while it's sealed and for
// 8s after that
func (c *char) a1IsShared(char *character.CharWrapper) bool {
	return c.accoladesShared[char.Index()] || char.StatusIsActive(a1SealedKey)
}

func (c *char) a1SealedCount() int {
	count := 0
	for _, char := range c.Core.Player.Chars() {
		if c.a1IsShared(char) {
			count++
		}
	}
	return count
}

func (c *char) a1OnSkill() {
	if c.Base.Ascension < 1 {
		return
	}

	for _, char := range c.Core.Player.Chars() {
		char.AddStatus(a1Key, 20*60, true)
	}
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}

	c.Core.Flags.Custom[reactable.StellarSwirlBonusMultKey] = 0.1
	c.Core.Flags.Custom[reactable.StellarSwirlInitStacksKey] = 3
	c.Core.Flags.Custom[reactable.PolestarFieldBonusStacksKey] = 1
}
