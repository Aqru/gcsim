package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Two holders: the team buff is up while either of them has both effects, and it never adds up.
func TestNightweaversTwoHolders(t *testing.T) {
	team := []member{
		{name: "nahida", weapon: "nightweaverslookingglass", refine: 5},
		{name: "lauma", weapon: "nightweaverslookingglass", refine: 1},
		{name: "xingqiu", weapon: "favoniussword", stats: "er=2"},
	}
	first, second, both := 0, 0, 0
	play(t, team, `
		nahida skill; xingqiu skill, attack:9; lauma skill; xingqiu attack:9;
		wait(300);
		lauma skill; xingqiu attack:9; wait(700);`, opts{seconds: 45, tick: func(c *core.Core) {
		full := func(i int) bool {
			ch := c.Player.ByIndex(i)
			return ch.StatModIsActive("prayer-of-the-far-north") && ch.StatModIsActive("new-moon-verse")
		}
		want := 0.0
		switch {
		case full(0) && full(1):
			both++
			want = 0.8
		case full(0):
			first++
			want = 0.8
		case full(1):
			second++
			want = 0.4
		}
		for i, ch := range c.Player.Chars() {
			for tag, mult := range map[attacks.AttackTag]float64{
				attacks.AttackTagBloom:            3,
				attacks.AttackTagHyperbloom:       2,
				attacks.AttackTagDirectLunarBloom: 1,
			} {
				got := ch.ReactBonus(info.AttackInfo{AttackTag: tag})
				if math.Abs(got-want*mult) > 1e-9 {
					t.Fatalf("f%v member %v tag %v: bonus %v, want %v", c.F, i, tag, got, want*mult)
				}
			}
		}
	}})
	if first == 0 || second == 0 || both == 0 {
		t.Errorf("frames with the first, second, both holders active: %v %v %v, want all three", first, second, both)
	}
}
