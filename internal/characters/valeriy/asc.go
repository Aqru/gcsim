package valeriy

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

const (
	a1Key      = "valeriy-a1"
	a1Momentum = 5
	a1Limit    = 80
)

// Each Electro hit of the active character, other than Valeriy, gives momentum while the shells fall
func (c *char) a1Init() {
	if c.Base.Ascension < 1 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok || !c.StatusIsActive(burstKey) {
			return
		}
		atk := args[1].(*info.AttackEvent)
		i := atk.Info.ActorIndex
		if atk.Info.Element != attributes.Electro || i != c.Core.Player.Active() || i == c.Index() {
			return
		}
		left := a1Limit*c.c4Mult() - c.a1Gained
		if left < 0.1 {
			return
		}
		gain := min(a1Momentum*c.c4Mult(), left)
		c.a1Gained += gain
		c.addMomentum(gain)
	}, a1Key)
}

// a4Bonus is the extra scaling of Offensive Directive from the momentum the shot consumed
func (c *char) a4Bonus(perPoint float64) float64 {
	if c.Base.Ascension < 4 {
		return 0
	}
	return perPoint * c.directiveMomentum
}
