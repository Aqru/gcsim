package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/glog"
)

const (
	momentumMax    = 100
	momentumMortar = 40
	momentumSkill  = 40
)

func (c *char) mortarReady() bool {
	return c.momentum >= momentumMortar
}

// addMomentum takes the amount with C4 already applied
func (c *char) addMomentum(amt float64) {
	limit := momentumMax + c.c4Limit()
	prev := c.momentum
	c.momentum = min(prev+amt, limit)
	c.c2OnExcess(prev + amt - limit)
	if c.Core.Flags.LogDebug {
		c.Core.Log.NewEvent("impact momentum gained", glog.LogCharacterEvent, c.Index()).
			Write("before", prev).
			Write("amount", amt).
			Write("after", c.momentum)
	}
}

func (c *char) takeMomentum() float64 {
	amt := c.momentum
	c.momentum = 0
	return amt
}
