package gear

import (
	"math"
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The game waits 4s on field and then takes 2 stacks on every tick of a 1s timer: 5s, 6s, ... The same goes for a holder
// that starts the fight on field with stacks.
func TestAlleyHunterLoss(t *testing.T) {
	holder := member{name: "fischl", weapon: "alleyhunter", params: "stacks=10"}
	other := member{name: "xingqiu", weapon: "harbingerofdawn"}
	want := []int{300, 360, 420, 480, 540}

	for _, tc := range []struct {
		name   string
		team   []member
		script string
	}{
		{"starts on field", []member{holder, other}, "wait(700);"},
		{"swaps in", []member{other, holder}, "fischl swap; wait(700);"},
	} {
		var losses []int
		entered, last := 0, 10.0
		play(t, tc.team, tc.script, opts{
			seconds: 13,
			setup: func(c *core.Core) {
				c.Events.Subscribe(event.OnCharacterSwap, func(...any) { entered = c.F }, "test-swap")
			},
			tick: func(c *core.Core) {
				var atk info.AttackEvent
				char := c.Player.Chars()[slices.IndexFunc(tc.team, func(m member) bool { return m.name == "fischl" })]
				char.ApplyAttackMods(&atk, nil)
				stacks := math.Round(atk.Snapshot.Stats[attributes.DmgP] / 0.02) // R1: 2% per stack
				if stacks < last {
					losses = append(losses, c.F-entered)
				}
				last = stacks
			},
		})
		ok := len(losses) == len(want)
		for i := 0; ok && i < len(want); i++ {
			ok = losses[i] >= want[i] && losses[i] <= want[i]+1
		}
		if !ok {
			t.Errorf("%v: stacks lost at %v, want %v", tc.name, losses, want)
		}
	}
}

// Off field the stacks come once a second, the first one after a full second, also for a holder that starts the fight there.
func TestAlleyHunterGainFromStart(t *testing.T) {
	team := []member{{name: "xingqiu", weapon: "harbingerofdawn"}, {name: "fischl", weapon: "alleyhunter"}}
	var gains []int
	last := 0.0
	play(t, team, "wait(700);", opts{seconds: 12, tick: func(c *core.Core) {
		var atk info.AttackEvent
		c.Player.ByIndex(1).ApplyAttackMods(&atk, nil)
		stacks := math.Round(atk.Snapshot.Stats[attributes.DmgP] / 0.02) // R1: 2% per stack
		if stacks > last {
			gains = append(gains, c.F)
		}
		last = stacks
	}})
	if len(gains) != 10 {
		t.Fatalf("stacks gained at %v, want 10 of them", gains)
	}
	for i, f := range gains {
		if want := 60 * (i + 1); f < want || f > want+1 {
			t.Errorf("stack %v gained on frame %v, want %v", i+1, f, want)
		}
	}
}
