package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Each burst hit of the off-field holder buffs the active character at once, not on the next 1s tick.
func TestAthameArtisTeamBuffOnHit(t *testing.T) {
	hits := 0
	play(t, []member{
		{name: "ayaka", weapon: "athameartis"},
		{name: "ganyu", weapon: "huntersbow"},
	}, "ayaka burst; ganyu attack:20;", opts{setup: func(c *core.Core) {
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			atk := args[1].(*info.AttackEvent)
			if atk.Info.ActorIndex != 0 || atk.Info.AttackTag != attacks.AttackTagElementalBurst || c.Player.Active() != 1 {
				return
			}
			hits++
			if left := c.Player.ByIndex(1).StatusDuration("athameartis-team-buff"); left != 180 {
				t.Errorf("frame %v: %v frames of the buff left after a hit, want 180", c.F, left)
			}
		}, "test-athame")
	}})
	if hits < 5 {
		t.Fatalf("%v burst hits off field, want at least 5", hits)
	}
}
