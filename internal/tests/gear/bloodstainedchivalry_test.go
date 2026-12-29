package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Free charged attacks belong to the holder that got the kill; a second holder's kill must not take
// them away from the first.
func TestBloodstainedChivalryTwoHolders(t *testing.T) {
	kill := func(c *core.Core, char int) {
		c.Events.Emit(event.OnTargetDied, c.Combat.Enemy(0), &info.AttackEvent{Info: info.AttackInfo{ActorIndex: char}})
	}
	free := func(c *core.Core) bool { return c.Player.StamPercentMod(action.ActionCharge) == -1 }
	swapped := false
	back := false
	play(t, []member{
		{name: "xiangling", weapon: "blacktassel", set: "bloodstainedchivalry", count: 4},
		{name: "rosaria", weapon: "blacktassel", set: "bloodstainedchivalry", count: 4},
	}, "xiangling attack; rosaria attack; xiangling attack;", opts{seconds: 8, tick: func(c *core.Core) {
		switch {
		case c.F == 1:
			kill(c, 0)
			if !free(c) {
				t.Error("no free charged attack after a kill")
			}
		case !swapped && c.Player.Active() == 1:
			swapped = true
			if free(c) {
				t.Error("the second holder got the bonus of the first")
			}
			kill(c, 1)
			if !free(c) {
				t.Error("no free charged attack for the second holder")
			}
		case swapped && !back && c.Player.Active() == 0:
			back = true
			if !free(c) {
				t.Error("the first holder lost the bonus to the second")
			}
		}
	}})
	if !back {
		t.Error("the first holder never came back")
	}
}
