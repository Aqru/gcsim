package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// epochalEnd returns the seconds from the given event of the holder to the end of Undying Radiance.
func epochalEnd(t *testing.T, script string, ev event.Event, nth int) float64 {
	t.Helper()
	start, end, seen := -1, -1, 0
	team := []member{
		{name: "ganyu", weapon: "huntersbow", set: "epochaladvent", count: 4},
		{name: "diona", weapon: "huntersbow"},
	}
	play(t, team, script, opts{
		seconds: 20,
		setup: func(c *core.Core) {
			c.Events.Subscribe(ev, func(args ...any) {
				if c.Player.Active() != 0 {
					return
				}
				seen++
				if seen == nth {
					start = c.F
				}
			}, "test-start")
		},
		tick: func(c *core.Core) {
			if start < 0 || end >= 0 {
				return
			}
			atk := &info.AttackEvent{Info: info.AttackInfo{Element: attributes.Cryo}}
			c.Player.ByIndex(0).ApplyAttackMods(atk, nil)
			if atk.Snapshot.Stats[attributes.CR] > 0 {
				return
			}
			end = c.F
		},
	})
	if start < 0 || end < 0 {
		t.Fatalf("start %v, end %v", start, end)
	}
	return float64(end-start) / 60
}

func TestEpochalAdventLosesOneSparkPerTimer(t *testing.T) {
	// back on field with 2 sparks and an attack at once: they go out 3 s and 6 s after the swap
	got := epochalEnd(t, "ganyu skill, attack; diona attack:2; ganyu attack; wait(600);", event.OnCharacterSwap, 1)
	if got < 5.9 || got > 6.2 {
		t.Errorf("buff ends %.2f s after the swap, want 6", got)
	}
}

func TestEpochalAdventGainKeepsTimer(t *testing.T) {
	// sparks at 0 s and about 2 s, lost at 3 s and 6 s from the first one
	got := epochalEnd(t, "ganyu skill; wait(90); ganyu attack; wait(600);", event.OnSkill, 1)
	if got < 5.9 || got > 6.2 {
		t.Errorf("buff ends %.2f s after the first spark, want 6", got)
	}
}
