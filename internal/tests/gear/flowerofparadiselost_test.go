package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// Barbara wears the set. Her first Lunar-Bloom is on the Dendro Traveler's lotus, which is not an opponent, so it
// gives no stack; the next one, on the enemy, does.
func TestFlowerOfParadiseLostLotus(t *testing.T) {
	lotus, foe := 0, 0 // frames of her first Lunar-Bloom on each
	afterLotus, afterFoe := false, false
	play(t, []member{
		{name: "luminedendro", weapon: "dullblade", stats: "er=2"},
		{name: "barbara", weapon: "apprenticesnotes", set: "flowerofparadiselost", count: 4},
		{name: "lauma", weapon: "apprenticesnotes"},
	}, "luminedendro burst; barbara skill; lauma skill, attack:3; barbara attack:4;", opts{
		seconds: 12,
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnLunarBloom, func(args ...any) {
				if args[1].(*info.AttackEvent).Info.ActorIndex != 1 {
					return
				}
				if _, ok := args[0].(*enemy.Enemy); !ok {
					lotus = c.F
				} else if foe == 0 {
					foe = c.F
				}
			}, "test-lunarbloom")
		},
		tick: func(c *core.Core) {
			buff := c.Player.ByIndex(1).StatusIsActive("flower-4pc-buff")
			if lotus > 0 && c.F == lotus+2 {
				afterLotus = buff
			}
			if foe > 0 && c.F == foe+2 {
				afterFoe = buff
			}
		},
	})
	if lotus == 0 || foe <= lotus+2 {
		t.Fatalf("Lunar-Bloom on the lotus at %v, on the enemy at %v, want both in this order", lotus, foe)
	}
	if afterLotus {
		t.Error("stack from Lunar-Bloom on the lotus")
	}
	if !afterFoe {
		t.Error("no stack from Lunar-Bloom on the enemy")
	}
}
