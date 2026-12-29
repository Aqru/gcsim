package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// selfHeals plays the holder in the second slot, runs trigger once while the holder is on field
// and returns the heals called name in % of the max HP of the holder; a heal on anybody else is an error.
func selfHeals(t *testing.T, holder, weapon, name string, trigger func(*core.Core)) []float64 {
	t.Helper()
	const owner = 1
	var heals []float64
	fired := false
	play(t, []member{
		{name: "bennett", weapon: "dullblade"},
		{name: holder, weapon: weapon, refine: 5},
	}, holder+" attack; wait(60);", opts{
		seconds: 5,
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnHeal, func(args ...any) {
				hi := args[0].(*info.HealInfo)
				if hi.Message != name || !fired {
					return
				}
				if target := args[1].(int); target != owner || hi.Caller != owner {
					t.Errorf("healed slot %v, caller %v, want the holder in slot %v", target, hi.Caller, owner)
				}
				heals = append(heals, 100*args[4].(float64)/c.Player.ByIndex(owner).MaxHP())
			}, "test-heals")
		},
		tick: func(c *core.Core) {
			if fired || c.Player.Active() != owner {
				return
			}
			fired = true
			trigger(c)
			c.Events.Unsubscribe(event.OnHeal, "test-heals")
		},
	})
	if !fired {
		t.Fatal("the holder never took the field")
	}
	return heals
}

func wantHeals(t *testing.T, got []float64, want ...float64) {
	t.Helper()
	ok := len(got) == len(want)
	for i := 0; ok && i < len(want); i++ {
		ok = math.Abs(got[i]-want[i]) < 1e-6
	}
	if !ok {
		t.Errorf("heals %v %% of max HP, want %v", got, want)
	}
}

func batch(count float64) func(*core.Core) {
	return func(c *core.Core) { c.QueueParticle("test", count, attributes.Pyro, 0) }
}

func TestOtherworldlyStoryHealsHolderPerParticle(t *testing.T) {
	const name = "Otherworldly Story (Proc)"
	wantHeals(t, selfHeals(t, "barbara", "otherworldlystory", name, batch(3)), 2, 2, 2)
	wantHeals(t, selfHeals(t, "barbara", "otherworldlystory", name, batch(1.5)), 2, 1)
}
