package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

// Only the holder's own Charged Attack grants the Bond of Life.
func TestCrimsonMoonsSemblanceOwnChargedAttack(t *testing.T) {
	bond := func(first, script string) (float64, run) {
		team := []member{{name: "xiangling", weapon: "crimsonmoonssemblance"}, {name: "ganyu", weapon: "huntersbow"}}
		if first == "ganyu" {
			team[0], team[1] = team[1], team[0]
		}
		most := 0.0
		r := play(t, team, script, opts{seconds: 10, tick: func(c *core.Core) {
			for _, ch := range c.Player.Chars() {
				if ch.Base.Key.String() == "xiangling" {
					most = max(most, ch.CurrentHPDebt()/ch.MaxHP())
				}
			}
		}})
		return most, r
	}

	got, r := bond("ganyu", "ganyu aim[hold=2,travel=40]; xiangling swap; wait(200);")
	if len(r.named("Frostflake Arrow")) == 0 {
		t.Fatal("Ganyu's arrow did not hit")
	}
	if got != 0 {
		t.Errorf("Bond of Life from an ally's Charged Attack: %.2f of Max HP, want 0", got)
	}
	if got, _ := bond("xiangling", "xiangling attack, charge; wait(100);"); got < 0.249 || got > 0.251 {
		t.Errorf("Bond of Life from the own Charged Attack: %.2f of Max HP, want 0.25", got)
	}
}
