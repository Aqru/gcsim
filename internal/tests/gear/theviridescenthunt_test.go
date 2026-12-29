package gear

import (
	"slices"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The Cyclone deals DMG every 0.5s for 4s: 8 hits, the first one 0.5s after the shot that made it.
func TestViridescentHuntHitsEightTimes(t *testing.T) {
	var shots, cyclone []int
	play(t, []member{{name: "fischl", weapon: "theviridescenthunt"}}, "fischl attack:20;", opts{seconds: 13, setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			switch abil := args[1].(*info.AttackEvent).Info.Abil; {
			case strings.HasPrefix(abil, "Normal"):
				shots = append(shots, c.F)
			case abil == "Viridescent":
				cyclone = append(cyclone, c.F)
			}
		}, "test-frames")
	}})
	if len(cyclone) != 8 {
		t.Fatalf("hits on frames %v, want 8 of them", cyclone)
	}
	if !slices.Contains(shots, cyclone[0]-30) {
		t.Errorf("first hit on frame %v, want 30 frames after one of the shots %v", cyclone[0], shots)
	}
}
