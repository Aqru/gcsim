package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// A normal attack gives one stack, no matter how many enemies it hits.
func TestGestOfTheMightyWolfStacks(t *testing.T) {
	bonus := func(enemies int) float64 {
		best := 0.0
		play(t, []member{{name: "noelle", weapon: "gestofthemightywolf"}}, "noelle attack;", opts{
			enemies: enemies, spread: 0.5, seconds: 3,
			tick: func(c *core.Core) { best = max(best, c.Player.ByIndex(0).Stat(attributes.DmgP)) },
		})
		return best
	}
	if one, three := bonus(1), bonus(3); one < 0.074 || one != three {
		t.Errorf("DMG bonus after one attack: %v on 1 enemy, %v on 3, want 0.075", one, three)
	}
}

// The 0.01s cooldown is shorter than a frame: the two hits of Varka's fifth attack come 1 frame apart
// and give a stack each.
func TestGestOfTheMightyWolfNextFrame(t *testing.T) {
	var got []float64
	play(t, []member{{name: "noelle", weapon: "gestofthemightywolf"}}, "noelle attack;", opts{
		seconds: 3,
		tick: func(c *core.Core) {
			if c.F != 1 && c.F != 2 {
				return
			}
			atk := &info.AttackEvent{Info: info.AttackInfo{AttackTag: attacks.AttackTagNormal}}
			c.Events.Emit(event.OnEnemyDamage, c.Combat.Enemy(0), atk, 1.0, false)
			got = append(got, c.Player.ByIndex(0).Stat(attributes.DmgP))
		},
	})
	if len(got) != 2 || got[0] < 0.074 || got[1] < 0.149 {
		t.Errorf("DMG bonus after hits on two frames in a row: %v, want 0.075 and 0.15", got)
	}
}
