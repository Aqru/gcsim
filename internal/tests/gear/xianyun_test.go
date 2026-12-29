package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// C4 heals 50/80/150% of ATK after 1/2/3 leaps.
func TestXianyunC4Heal(t *testing.T) {
	for script, want := range map[string]float64{
		"xianyun skill, high_plunge;":               0.5,
		"xianyun skill, skill, high_plunge;":        0.8,
		"xianyun skill, skill, skill, high_plunge;": 1.5,
	} {
		var got []float64
		play(t, []member{{name: "xianyun", cons: 4, weapon: "apprenticesnotes"}}, script, opts{seconds: 10, setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnHeal, func(args ...any) {
				if args[0].(*info.HealInfo).Message == "Mystery Millet Gourmet (C4)" {
					got = append(got, args[4].(float64)/c.Player.ByIndex(0).TotalAtk())
				}
			}, "test-heal")
		}})
		if len(got) != 1 || math.Abs(got[0]-want) > 1e-6 {
			t.Errorf("%v heals %v of ATK, want one of %v", script, got, want)
		}
	}
}
