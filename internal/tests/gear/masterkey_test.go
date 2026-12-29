package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// checkCoreReaction plays a bloom team and wants every reaction e the holder (second member) triggers
// on a dendro core to start the 12s buff anew.
func checkCoreReaction(t *testing.T, e event.Event, holder member, buff string) {
	t.Helper()
	at := -1
	seen := 0
	play(t, []member{
		{name: "nahida", weapon: "apprenticesnotes", stats: "er=2"},
		holder,
		{name: "xingqiu", weapon: "dullblade", stats: "er=2"},
	}, "while 1 { nahida skill; xingqiu skill, burst; "+holder.name+" skill, attack:6; }", opts{
		setup: func(c *core.Core) {
			c.Events.Subscribe(e, func(args ...any) {
				if args[1].(*info.AttackEvent).Info.ActorIndex == 1 {
					at = c.F
				}
			}, "test-core-reaction")
		},
		tick: func(c *core.Core) {
			if at < 0 {
				return
			}
			seen++
			if got := c.Player.ByIndex(1).StatusExpiry(buff); got < at+12*60 {
				t.Errorf("reaction on a core at frame %v: %v ends at %v, want %v or later", at, buff, got, at+12*60)
			}
			at = -1
		},
	})
	if seen == 0 {
		t.Error("the holder never reacted with a dendro core")
	}
}

func TestMasterKeyCoreReactions(t *testing.T) {
	checkCoreReaction(t, event.OnHyperbloom, member{name: "beidou", weapon: "masterkey"}, "masterkey-em")
	checkCoreReaction(t, event.OnBurgeon, member{name: "dehya", weapon: "masterkey"}, "masterkey-em")
}
