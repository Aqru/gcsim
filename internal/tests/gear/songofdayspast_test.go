package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// "Only a single instance can exist at once": a second holder adds healing, not a second bonus per hit.
func TestSongOfDaysPastTwoHolders(t *testing.T) {
	const heal = 1000.0
	flat := func(second string) []float64 {
		team := []member{
			{name: "fischl", weapon: "huntersbow"},
			{name: "bennett", weapon: "dullblade", set: "songofdayspast", count: 4},
			{name: "jean", weapon: "dullblade", set: second, count: 4},
		}
		r := play(t, team, "wait(400); fischl attack:5; fischl attack:3; wait(60);", opts{
			seconds: 15,
			tick: func(c *core.Core) {
				if c.F == 10 {
					c.Player.Heal(info.HealInfo{Caller: 1, Target: 0, Type: info.HealTypeAbsolute, Message: "test", Src: heal})
				}
			},
		})
		var out []float64
		for _, h := range r.named("Normal") {
			out = append(out, h.Info.FlatDmg)
		}
		return out
	}
	one, two := flat(""), flat("songofdayspast")
	if len(one) != 8 || len(two) != 8 {
		t.Fatalf("hits: %v and %v, want 8", len(one), len(two))
	}
	for i := range one {
		if one[i] != two[i] || (one[i] > 0) != (i < 5) {
			t.Errorf("hit %v: flat damage %v with one holder, %v with two; want the same, on 5 hits only", i+1, one[i], two[i])
		}
	}
}
