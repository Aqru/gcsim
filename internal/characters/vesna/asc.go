package vesna

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a4Key = "vesna-a4"

	a1MaxStacks = 6
	a1Dur       = 20 * 60
)

// a1AddStack adds a stack of Disciplinary Action. Each stack has its own duration, at max stacks
// the oldest one is refreshed.
func (c *char) a1AddStack() {
	if c.Base.Ascension < 1 {
		return
	}

	c.a1Expire()
	if len(c.a1Stacks) == a1MaxStacks {
		c.a1Stacks = slices.Delete(c.a1Stacks, 0, 1)
	}
	c.a1Stacks = append(c.a1Stacks, c.TimePassed+a1Dur)
	c.Core.Log.NewEvent("vesna a1 stack added", glog.LogCharacterEvent, c.Index()).Write("stacks", len(c.a1Stacks))
}

func (c *char) a1Clear() {
	c.a1Stacks = c.a1Stacks[:0]
}

func (c *char) a1Expire() {
	c.a1Stacks = slices.DeleteFunc(c.a1Stacks, func(expiry int) bool { return expiry <= c.TimePassed })
}

func (c *char) a1StackCount() int {
	c.a1Expire()
	return len(c.a1Stacks)
}

// a1Mult is the multiplier of the original DMG of Spirit Blades
func (c *char) a1Mult() float64 {
	return 1.0 + 0.1*float64(c.a1StackCount())
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}

	cryoOrAnemo := 0
	other := 0
	for _, char := range c.Core.Player.Chars() {
		switch char.Base.Element {
		case attributes.Cryo, attributes.Anemo:
			cryoOrAnemo++
		default:
			other++
		}
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.06 * float64(cryoOrAnemo) * c.c4Mult()
	m[attributes.EM] = 25 * float64(other) * c.c4Mult()
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(a4Key, -1),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			if !c.hasRadiance() {
				return nil
			}
			return m
		},
	})
}
