package lohen

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// A hit of a teammate gives 20 Will to Win if its DMG is at least 1000% of his Base ATK, or else 1.
// With A1 it gives 60 more from 3000%. Each teammate gives each of the kinds once every 0.1s.
const (
	willSmall = iota
	willBig
	willA1
	willKinds
)

const willICD = 0.1 * 60

func (c *char) willInit() {
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if !c.StatusIsActive(skillKey) {
			return
		}

		atk := args[1].(*info.AttackEvent)
		dmg := args[2].(float64)
		if atk.Info.ActorIndex == c.Index() || dmg <= 0 {
			return
		}

		base := c.Stat(attributes.BaseATK)
		if dmg >= 10*base {
			c.gainWill(atk.Info.ActorIndex, willBig, 20)
		} else {
			c.gainWill(atk.Info.ActorIndex, willSmall, 1)
		}
		if c.Base.Ascension >= 1 && dmg >= 30*base {
			c.gainWill(atk.Info.ActorIndex, willA1, 60)
		}
	}, "lohen-will-to-win")
}

func (c *char) gainWill(from, kind int, amt float64) {
	if c.Core.F < c.willSrc[from][kind] {
		return
	}
	c.willSrc[from][kind] = c.Core.F + willICD

	if c.Base.Cons >= 1 {
		amt *= 5
	}
	c.will = min(c.will+amt, c.maxWill())
	c.Core.Log.NewEvent("lohen gained will to win", glog.LogCharacterEvent, c.Index()).
		Write("from", from).
		Write("amt", amt).
		Write("will", c.will)
}

func (c *char) maxWill() float64 {
	if c.Base.Cons >= 1 {
		return 300
	}
	return 100
}

// useWill is the Will to Win a special skill or a burst takes. At C6 it is not consumed if the
// refill of Joy is ready.
func (c *char) useWill() float64 {
	if !c.StatusIsActive(skillKey) {
		return 0
	}
	will := c.will
	if !c.c6Ready() {
		c.will = 0
	}
	c.Core.Log.NewEvent("lohen used will to win", glog.LogCharacterEvent, c.Index()).
		Write("amt", will).
		Write("left", c.will)
	return will
}

func willMult(will float64) float64 {
	return 1 + 0.004*will
}
