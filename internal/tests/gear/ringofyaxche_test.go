package gear

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// The bonus follows Max HP at the time of each hit, not at the time of the skill.
func TestRingOfYaxcheCurrentHP(t *testing.T) {
	hp := make([]float64, attributes.EndStatType)
	added := false
	var bonus, maxHP []float64
	play(t, []member{{name: "barbara", weapon: "ringofyaxche"}}, "barbara skill, attack:4;", opts{setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			atk := args[1].(*info.AttackEvent)
			if !strings.HasPrefix(atk.Info.Abil, "Normal") {
				return
			}
			char := c.Player.ByIndex(0)
			bonus = append(bonus, atk.Snapshot.Stats[attributes.DmgP])
			maxHP = append(maxHP, char.MaxHP())
			if !added {
				added = true
				hp[attributes.HP] = 5000
				char.AddStatMod(character.StatMod{
					Base:         modifier.NewBase("test-hp", -1),
					AffectedStat: attributes.HP,
					Amount:       func() []float64 { return hp },
				})
			}
		}, "test")
	}})
	if len(bonus) < 3 {
		t.Fatalf("normal hits: %v, want at least 3", len(bonus))
	}
	last := len(bonus) - 1
	if maxHP[last] < maxHP[0]+4999 || maxHP[last] > 26000 {
		t.Fatalf("max HP %v: want +5000 after the first hit and below the cap", maxHP)
	}
	for _, i := range []int{0, last} {
		if want := maxHP[i] / 1000 * 0.006; math.Abs(bonus[i]-want) > 1e-6 {
			t.Errorf("hit %v at %.0f max HP: bonus %.4f, want %.4f", i, maxHP[i], bonus[i], want)
		}
	}
}
