package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// The energy goes to the other party members only.
func TestFrostbreath(t *testing.T) {
	team := []member{
		{name: "kaeya", weapon: "dullblade"},
		{name: "xiangling", weapon: "frostbreath"},
		{name: "bennett", weapon: "dullblade"},
	}
	got := map[int]int{}
	melts := 0
	play(t, team, "kaeya skill; xiangling burst;", opts{setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnMelt, func(args ...any) {
			if args[1].(*info.AttackEvent).Info.ActorIndex == 1 {
				melts++
			}
		}, "test-melt")
		c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
			if args[3].(string) == "frostbreath-energy" {
				got[args[0].(*character.CharWrapper).Index()]++
			}
		}, "test-energy")
	}})
	if melts == 0 {
		t.Fatal("no melt by the holder")
	}
	if got[1] != 0 {
		t.Error("the holder got the energy meant for other members")
	}
	if got[0] != 1 || got[2] != 1 {
		t.Errorf("energy procs of the others: %v, want one each", got)
	}
}
