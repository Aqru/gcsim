package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// spineStacks plays diluc (Serpent Spine R1, 6% per stack) on field for 12s, drains the
// given member at the given frame and returns diluc's stacks by frame.
func spineStacks(t *testing.T, start string, victim, frame int) map[int]int {
	t.Helper()
	out := map[int]int{}
	base := 0.0
	play(t, []member{
		{name: "diluc", weapon: "serpentspine", params: "stacks=" + start},
		{name: "bennett", weapon: "dullblade"},
	}, "wait(720);", opts{seconds: 12, tick: func(c *core.Core) {
		if c.F == 1 {
			base = c.Player.ByIndex(0).Stat(attributes.DmgP) - map[string]float64{"0": 0, "2": 0.12, "5": 0.3}[start]
		}
		if c.F == frame {
			c.Player.Drain(info.DrainInfo{ActorIndex: victim, Abil: "test", Amount: 100, External: true})
		}
		out[c.F] = int((c.Player.ByIndex(0).Stat(attributes.DmgP)-base)/0.06 + 0.5)
	}})
	return out
}

func TestSerpentSpineIgnoresHitsOnOthers(t *testing.T) {
	if got := spineStacks(t, "5", 1, 300)[310]; got != 5 {
		t.Errorf("stacks after bennett was hit: %v, want 5", got)
	}
	if got := spineStacks(t, "5", 0, 300)[310]; got != 4 {
		t.Errorf("stacks after diluc was hit: %v, want 4", got)
	}
}

func TestSerpentSpineHitRestartsTimer(t *testing.T) {
	// the old common timer would tick at 480
	for _, tc := range []struct {
		start         string
		frame         int
		before, after int // frames
		low           int // stacks before the new timer ends
	}{
		{"5", 400, 635, 645, 4},
		{"2", 400, 635, 645, 2}, // third stack at 240, lost at 400
		{"0", 200, 453, 463, 0},
	} {
		s := spineStacks(t, tc.start, 0, tc.frame)
		if s[tc.before] != tc.low || s[tc.after] != tc.low+1 {
			t.Errorf("start %v, hit at %v: %v stacks at %v and %v at %v, want %v and %v", tc.start, tc.frame,
				s[tc.before], tc.before, s[tc.after], tc.after, tc.low, tc.low+1)
		}
	}
}
