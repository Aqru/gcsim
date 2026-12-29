package gear

import (
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// The burst of the second holder feeds the first one, and nobody gets the effect twice at once.
func TestTheExileTwoHolders(t *testing.T) {
	team := []member{
		{name: "bennett", weapon: "dullblade", set: "theexile", count: 4},
		{name: "fischl", weapon: "huntersbow", set: "theexile", count: 4},
		{name: "xiangling", weapon: "beginnersprotector"},
	}
	ticks := make([]int, len(team))
	play(t, team, "bennett burst; fischl burst; wait(600);", opts{
		seconds: 12,
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
				if args[3].(string) == "exile-4pc" {
					ticks[args[0].(interface{ Index() int }).Index()]++
				}
			}, "test-exile")
		},
	})
	if want := []int{3, 3, 3}; !slices.Equal(ticks, want) {
		t.Errorf("exile ticks per character: %v, want %v", ticks, want)
	}
}
