package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// haloBonus is the Lunar-Charged bonus of every party member; the test teams have no other source of it.
func haloBonus(c *core.Core) []float64 {
	var out []float64
	for _, ch := range c.Player.Chars() {
		out = append(out, ch.ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagReactionLunarCharge}))
	}
	return out
}

// The buff goes to the whole party, also to the members who stand after the holder in the team.
func TestFracturedHaloWholeParty(t *testing.T) {
	team := []member{
		{name: "xingqiu", weapon: "favoniussword"},
		{name: "zhongli", weapon: "fracturedhalo", refine: 1},
		{name: "fischl", weapon: "favoniuswarbow"},
	}
	r := play(t, team, "wait(1); zhongli skill[hold=1]; wait(60);", opts{seconds: 5})
	for i, got := range haloBonus(r.c) {
		if math.Abs(got-0.4) > 1e-9 {
			t.Errorf("member %v has %v, want 0.4", i, got)
		}
	}
}

// Two holders: the last created shield sets the team buff, whoever of them stands later in the team.
func TestFracturedHaloTwoHolders(t *testing.T) {
	team := []member{
		{name: "zhongli", weapon: "fracturedhalo", refine: 1},
		{name: "thoma", weapon: "fracturedhalo", refine: 5},
	}
	check := func(when string, r run, want float64) {
		t.Helper()
		for i, got := range haloBonus(r.c) {
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("%v: member %v has %v, want %v", when, i, got, want)
			}
		}
	}
	zhongli := "zhongli skill[hold=1]; wait(60);"
	check("zhongli", play(t, team, zhongli, opts{seconds: 4}), 0.4)
	check("then thoma", play(t, team, zhongli+"thoma skill; wait(60);", opts{seconds: 6}), 0.8)
	check("zhongli again", play(t, team, "thoma skill; wait(60);"+zhongli, opts{seconds: 6}), 0.4)
	check("expired", play(t, team, zhongli+"wait(1200);", opts{seconds: 28}), 0)
}
