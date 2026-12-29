package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// Every reaction of the team, on an enemy or on a dendro core, is one stack of 24 EM.
func TestStarsealedEdictHyperbloom(t *testing.T) {
	base, reactions, onCores := 0.0, 0, 0
	play(t, []member{
		{name: "nahida", weapon: "starsealededict"},
		{name: "kuki", weapon: "dullblade"},
		{name: "xingqiu", weapon: "dullblade", stats: "er=2"},
	}, "nahida attack:2; xingqiu skill, burst, attack:2; nahida attack:4, skill; kuki skill, attack:10;", opts{
		seconds: 15,
		setup: func(c *core.Core) {
			for e := event.ReactionEventStartDelim + 1; e < event.ReactionEventEndDelim; e++ {
				c.Events.Subscribe(e, func(...any) {
					if !c.Player.ByIndex(0).StatModIsActive("starsealed-em-buff") {
						return
					}
					if e == event.OnHyperbloom && reactions < 3 {
						onCores++
					}
					reactions++
				}, "test-reactions")
			}
		},
		tick: func(c *core.Core) {
			nahida := c.Player.ByIndex(0)
			if !nahida.StatModIsActive("starsealed-em-buff") {
				base = nahida.Stat(attributes.EM)
				return
			}
			want := 48 + 24*float64(min(reactions, 3))
			if got := nahida.Stat(attributes.EM) - base; got < want-0.01 || got > want+0.01 {
				t.Fatalf("frame %v: %v EM after %v reactions, want %v", c.F, got, reactions, want)
			}
		},
	})
	if onCores == 0 {
		t.Error("no hyperbloom among the first three reactions")
	}
}
