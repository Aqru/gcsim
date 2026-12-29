package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// Sprinting adds 16/20/24/28/32% of the holder's full ATK to Normal Attacks.
func TestSturdyBoneAddsShareOfFullAtk(t *testing.T) {
	for refine := 1; refine <= 5; refine++ {
		var atk float64
		r := play(t, []member{{name: "ayaka", weapon: "sturdybone", refine: refine, stats: "atk=300 atk%=0.5"}},
			"ayaka attack:2, dash, attack:2;", opts{tick: func(c *core.Core) {
				atk = c.Player.ByIndex(0).TotalAtk()
			}})
		hits := r.named("Normal")
		if len(hits) != 4 {
			t.Fatalf("R%v: normals: %v, want 4", refine, len(hits))
		}
		share := 0.12 + 0.04*float64(refine)
		for i, want := range []float64{0, 0, share * atk, share * atk} {
			if got := hits[i].Info.FlatDmg; math.Abs(got-want) > 0.01 {
				t.Errorf("R%v: normal %v adds %.2f damage, want %.2f (ATK %.2f)", refine, i+1, got, want, atk)
			}
		}
	}
}

// The stamina discount is for the holder's own sprints: not for Charged Attacks and not for the team.
func TestSturdyBoneDiscountsOnlyHolderSprint(t *testing.T) {
	type use struct {
		char int
		act  action.Action
	}
	discount := make(map[use]float64)
	holder := func(name string) member { return member{name: name, weapon: "sturdybone"} }
	play(t, []member{holder("ayaka"), {name: "furina", weapon: "dullblade"}, holder("bennett")},
		"ayaka dash, attack, charge; furina dash, attack, charge; bennett dash, attack, charge;",
		opts{setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnStamUse, func(args ...any) {
				a := args[0].(action.Action)
				discount[use{c.Player.Active(), a}] = c.Player.StamPercentMod(a)
			}, "test-stam")
		}})
	want := map[use]float64{
		{0, action.ActionDash}: -0.15, {0, action.ActionCharge}: 0,
		{1, action.ActionDash}: 0, {1, action.ActionCharge}: 0,
		{2, action.ActionDash}: -0.15, {2, action.ActionCharge}: 0,
	}
	for u, w := range want {
		if got, ok := discount[u]; !ok || math.Abs(got-w) > 1e-9 {
			t.Errorf("char %v %v: stamina discount %v (used: %v), want %v", u.char, u.act, got, ok, w)
		}
	}
}
