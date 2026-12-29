package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Two holders share the 3s cooldown: it sits on the characters who receive the energy.
func TestScholarTwoHoldersShareCooldown(t *testing.T) {
	team := []member{
		{name: "bennett", weapon: "dullblade", set: "scholar", count: 4},
		{name: "fischl", weapon: "huntersbow", set: "scholar", count: 4},
	}
	frames := map[int][]int{}
	play(t, team, "wait(60); fischl swap; wait(120); bennett swap; wait(120); fischl swap; wait(300);", opts{
		seconds: 12,
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "scholar-4pc" {
					i := args[0].(interface{ Index() int }).Index()
					frames[i] = append(frames[i], c.F)
				}
			}, "test-scholar")
			// a particle every 0.5s
			c.Events.Subscribe(event.OnTick, func(...any) {
				if c.F%30 == 0 {
					c.Player.DistributeParticle(character.Particle{Source: "test", Num: 1, Ele: attributes.Electro})
				}
			}, "test-particles")
		},
	})
	if len(frames[0]) != 0 {
		t.Errorf("the sword user got energy at %v", frames[0])
	}
	got := frames[1]
	if len(got) < 3 {
		t.Fatalf("the bow user got energy at %v, want at least 3 times", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i]-got[i-1] < 180 {
			t.Errorf("energy at %v and %v, want 180 frames between", got[i-1], got[i])
		}
	}
}
