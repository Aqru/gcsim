package gear

import (
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// The heal modifier is unique on each party member: the burst of a second holder replaces the heal of the first
// one. Energy belongs to the holder and always ticks 3 times.
func TestPrototypeAmberHealReplaced(t *testing.T) {
	var heals [2][]int
	var energy [2]int
	var bursts []int
	play(t, []member{
		{name: "nahida", weapon: "prototypeamber", refine: 5, stats: "er=3"},
		{name: "lisa", weapon: "prototypeamber", refine: 1, stats: "er=3"},
	}, "nahida burst; lisa burst; wait(600);", opts{setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnBurst, func(...any) { bursts = append(bursts, c.F) }, "test")
		c.Events.Subscribe(event.OnHeal, func(args ...any) {
			h := args[0].(*info.HealInfo)
			if h.Message == "Prototype Amber" && h.Target == 0 {
				heals[h.Caller] = append(heals[h.Caller], c.F)
			}
		}, "test")
		c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
			if args[3].(string) == "prototype-amber" {
				energy[args[0].(*character.CharWrapper).Index()]++
			}
		}, "test")
	}})
	if len(bursts) != 2 || bursts[1]-bursts[0] >= 240 {
		t.Fatalf("bursts at %v, want two within 4s", bursts)
	}
	late := slices.IndexFunc(heals[0], func(f int) bool { return f > bursts[1] })
	if late >= 0 || len(heals[1]) != 3 {
		t.Errorf("bursts %v, heals of the first holder %v and of the second %v: want none of the first after the second burst, then 3", bursts, heals[0], heals[1])
	}
	if energy != [2]int{3, 3} {
		t.Errorf("energy ticks: %v, want 3 for each holder", energy)
	}
}
