package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// killBy reports the death of the enemy to the weapons; targets of the test sims have no HP to lose.
func killBy(slot int) func(*core.Core) {
	return func(c *core.Core) {
		c.Events.Emit(event.OnTargetDied, c.Combat.Enemy(0), &info.AttackEvent{Info: info.AttackInfo{ActorIndex: slot}})
	}
}

func TestRecurveBowHealsHolder(t *testing.T) {
	const name = "Recurve Bow (Proc)"
	wantHeals(t, selfHeals(t, "yelan", "recurvebow", name, killBy(1)), 16)
	wantHeals(t, selfHeals(t, "yelan", "recurvebow", name, killBy(0)))
}
