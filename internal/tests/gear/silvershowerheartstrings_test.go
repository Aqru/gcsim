package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Healing a holder who has no Bond of Life must not give the Bond of Life stack; gaining Bond of Life must.
func TestSilvershowerHeartstringsBondStack(t *testing.T) {
	team := []member{
		{name: "barbara", weapon: "apprenticesnotes"},
		{name: "yelan", weapon: "silvershowerheartstrings"},
	}
	for _, tc := range []struct {
		name string
		bond float64
		want float64
	}{
		{"healed without bond", 0, 0},
		{"bond gained", 0.1, 0.12},
	} {
		healed, before := false, 0.0
		r := play(t, team, "barbara skill, burst; wait(60);", opts{seconds: 6, setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnHeal, func(args ...any) {
				if args[1].(int) == 1 && args[0].(*info.HealInfo).Caller == 0 {
					healed = true
				}
			}, "test-heal")
			c.Events.Subscribe(event.OnTick, func(...any) {
				if c.F == 1 {
					before = c.Player.ByIndex(1).Stat(attributes.HPP) // main stat of the bow and passives
				}
				if c.F == 30 {
					c.Player.ByIndex(1).ModifyHPDebtByRatio(tc.bond)
				}
			}, "test-bond")
		}})
		if !healed {
			t.Fatalf("%v: the holder was never healed", tc.name)
		}
		if got := r.c.Player.ByIndex(1).Stat(attributes.HPP) - before; math.Abs(got-tc.want) > 0.001 {
			t.Errorf("%v: Max HP bonus of the holder %.3f, want %.3f", tc.name, got, tc.want)
		}
	}
}
