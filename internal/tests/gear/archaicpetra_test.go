package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The Hydro bonus from Lunar-Crystallize needs the holder on field and the holder's own reaction.
func TestArchaicPetraLunarCrystallize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		petra  string
		script string
		want   bool
	}{
		{"holder on field, reaction of another", "barbara", "zhongli skill; barbara attack:12;", false},
		{"holder off field, own reaction", "zhongli", "zhongli skill; barbara attack:12;", false},
		{"holder on field, own reaction", "zhongli", "barbara attack:4; zhongli skill, attack;", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			team := []member{
				{name: "barbara", weapon: "apprenticesnotes"},
				{name: "zhongli", weapon: "beginnersprotector"},
				{name: "columbina", weapon: "apprenticesnotes"},
			}
			for i := range team {
				if team[i].name == tc.petra {
					team[i].set, team[i].count = "archaicpetra", 4
				}
			}
			reactions, buffed := 0, false
			play(t, team, tc.script, opts{
				seconds: 12,
				setup: func(c *core.Core) {
					c.Events.Subscribe(event.OnLunarCrystallize, func(args ...any) {
						ae := args[1].(*info.AttackEvent)
						if ae.Info.ActorIndex != 1 {
							t.Errorf("reaction of %v, want zhongli", ae.Info.ActorIndex)
						}
						// the last case counts the reactions on field, the others the matching side
						if onField := c.Player.Active() == 1; onField == tc.want {
							reactions++
						}
					}, "test-lcr")
				},
				tick: func(c *core.Core) {
					buffed = buffed || c.Player.ByIndex(0).StatModIsActive("archaic-4pc")
				},
			})
			if reactions == 0 {
				t.Fatal("no Lunar-Crystallize")
			}
			if buffed != tc.want {
				t.Errorf("buff %v, want %v", buffed, tc.want)
			}
		})
	}
}
