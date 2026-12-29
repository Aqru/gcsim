package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

// Only the holder's own Plunge, Skill and Burst give the CRIT DMG buffs.
func TestVividNotionsOwnActionsOnly(t *testing.T) {
	const holder = 1
	buffs := []string{"dawns-first-hue", "twilights-splendor"}
	own, foreign := map[string]bool{}, map[string]bool{}
	play(t, []member{
		{name: "gaming", weapon: "wastergreatsword"},
		{name: "varesa", weapon: "vividnotions"},
	}, `gaming skill, low_plunge, burst; varesa skill, charge, high_plunge;`, opts{tick: func(c *core.Core) {
		for _, b := range buffs {
			if !c.Player.ByIndex(holder).StatusIsActive(b) {
				continue
			}
			if c.Player.Active() == holder {
				own[b] = true
			} else if len(own) == 0 {
				foreign[b] = true
			}
		}
	}})
	for _, b := range buffs {
		if foreign[b] {
			t.Errorf("%v: given by a teammate's action", b)
		}
		if !own[b] {
			t.Errorf("%v: not given by the holder's own action", b)
		}
	}
}
