package gear

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

type reverieStep struct {
	frame int
	bonus float64
}

// reverieSteps returns every change of the off-field holder's DMG bonus.
func reverieSteps(t *testing.T, script string, seconds int) []reverieStep {
	t.Helper()
	var steps []reverieStep
	last := 0.5
	play(t, []member{
		{name: "nahida", weapon: "magicguide"},
		{name: "xiangling", weapon: "blacktassel"},
		{name: "sucrose", weapon: "magicguide", set: "unfinishedreverie", count: 4},
	}, script, opts{seconds: seconds, tick: func(c *core.Core) {
		v := math.Round(c.Player.ByIndex(2).Stat(attributes.DmgP)*10) / 10
		if v != last {
			steps = append(steps, reverieStep{c.F, v})
			last = v
		}
	}})
	return steps
}

func TestUnfinishedReverieStepsEverySecond(t *testing.T) {
	// nothing burns for 10s, then Guoba sets the enemy on fire
	steps := reverieSteps(t, "wait(660); nahida skill; xiangling skill; wait(600);", 20)
	want := []float64{0.4, 0.3, 0.2, 0.1, 0, 0.1, 0.2, 0.3}
	if len(steps) < len(want) {
		t.Fatalf("steps %v, want bonuses %v", steps, want)
	}
	if f := steps[0].frame; f < 359 || f > 362 {
		t.Errorf("first loss on frame %v, want 6s", f)
	}
	for i, w := range want {
		if steps[i].bonus != w {
			t.Fatalf("steps %v, want bonuses %v", steps, want)
		}
		if i == 0 || i == 5 {
			continue // start of the fall and of the rise
		}
		if d := steps[i].frame - steps[i-1].frame; d != 60 {
			t.Errorf("step to %v took %v frames, want 60", w, d)
		}
	}
}

// The rise does not wait for the second of the last fall: the first check that sees Burning adds 10%.
func TestUnfinishedReverieRisesRightAfterFall(t *testing.T) {
	for wait := 300; wait < 360; wait += 10 {
		burning, last, rise := 0, 0.5, 0
		play(t, []member{
			{name: "nahida", weapon: "magicguide"},
			{name: "xiangling", weapon: "blacktassel"},
			{name: "sucrose", weapon: "magicguide", set: "unfinishedreverie", count: 4},
		}, fmt.Sprintf("wait(%v); nahida skill; xiangling skill; wait(300);", wait), opts{seconds: 12, tick: func(c *core.Core) {
			if burning == 0 && c.Combat.Enemies()[0].(*enemy.Enemy).IsBurning() {
				burning = c.F
			}
			v := math.Round(c.Player.ByIndex(2).Stat(attributes.DmgP)*10) / 10
			if rise == 0 && v > last {
				rise = c.F
			}
			last = v
		}})
		if burning == 0 || rise == 0 {
			t.Fatalf("wait %v: burning from %v, rise at %v", wait, burning, rise)
		}
		if d := rise - burning; d > 31 {
			t.Errorf("wait %v: burning from %v, rise at %v, want within 0.5s", wait, burning, rise)
		}
	}
}
