package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// step is one action of a script and the frames until the next one.
type step struct {
	act action.Action
	gap int
}

func steps(t *testing.T, team []member, script string, o opts) []step {
	t.Helper()
	var out []step
	last := 0
	o.setup = func(c *core.Core) {
		c.Events.Subscribe(event.OnActionExec, func(args ...any) {
			if len(out) > 0 {
				out[len(out)-1].gap = c.F - last
			}
			last = c.F
			out = append(out, step{act: args[1].(action.Action)})
		}, "test-steps")
	}
	play(t, team, script, o)
	return out
}

// checkSpeed compares two runs of one script from step number from: normal attacks have to be
// faster, charged attacks too if charged is set, everything else keeps its length. Scripts avoid
// cancels right at the hitmark, attack speed does not shorten those.
func checkSpeed(t *testing.T, base, got []step, from int, charged bool) {
	t.Helper()
	if len(base) != len(got) || len(base) <= from+1 {
		t.Fatalf("steps: %v and %v", base, got)
	}
	for i := from; i < len(base)-1; i++ {
		faster := base[i].act == action.ActionAttack || base[i].act == action.ActionCharge && charged
		if faster && got[i].gap >= base[i].gap || !faster && got[i].gap != base[i].gap {
			t.Errorf("step %v %v: %v frames, %v without the item", i, base[i].act, got[i].gap, base[i].gap)
		}
	}
}

// Normal Attack SPD +10% covers the first normal attack after another action, and no charged attack.
func TestDesertPavilionChronicleSpeed(t *testing.T) {
	script := "wanderer charge, dash, attack:2, charge, attack, charge, attack, dash;"
	team := func(count int) []member {
		return []member{{name: "wanderer", weapon: "apprenticesnotes", set: "desertpavilionchronicle", count: count}}
	}
	checkSpeed(t, steps(t, team(2), script, opts{}), steps(t, team(4), script, opts{}), 1, false)
}
