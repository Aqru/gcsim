package gear

import (
	"fmt"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// While Path of Conflict is active, a hit grants the other buff again for 1s if it has already run out.
func TestDisasterAndRemorseRegrantsExpiredBuff(t *testing.T) {
	const path, buff = "path-of-conflict", "irreparable"
	hit, before, after, lost, late := 0, false, 0, false, false
	var c *core.Core
	play(t, []member{{name: "xiangling", weapon: "disasterandremorse"}},
		"xiangling skill; wait(400); xiangling attack; wait(700); xiangling attack; wait(100);", opts{
			setup: func(core *core.Core) {
				c = core
				c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
					if args[1].(*info.AttackEvent).Info.Abil == "Normal 0" && hit == 0 {
						hit = c.F
						before = lost
					}
				}, "test-hit")
			},
			tick: func(c *core.Core) {
				x := c.Player.ByIndex(0)
				switch active := x.StatusIsActive(buff); {
				case hit == 0:
					lost = x.StatusIsActive(path) && !active
				case active && x.StatusIsActive(path):
					after++
				case active:
					late = true
				}
			},
		})
	if hit == 0 || !before {
		t.Fatalf("setup: hit at %v, buff expired before it: %v", hit, before)
	}
	if after < 55 || after > 75 {
		t.Errorf("buff lasted %v frames after the hit, want about 60", after)
	}
	if late {
		t.Error("buff active without Path of Conflict")
	}
}

// A hit on the very frame Path of Conflict ends must not grant the buff again.
func TestDisasterAndRemorseEndsWithPath(t *testing.T) {
	const path = "path-of-conflict"
	for wait := 985; wait < 1000; wait++ {
		started, late := false, 0
		script := fmt.Sprintf("xiangling skill; wait(%v); xiangling attack; wait(100);", wait)
		play(t, []member{{name: "xiangling", weapon: "disasterandremorse"}}, script, opts{seconds: 25, tick: func(c *core.Core) {
			x := c.Player.ByIndex(0)
			started = started || x.StatusIsActive(path)
			if started && !x.StatusIsActive(path) && (x.StatusIsActive("irreparable") || x.StatusIsActive("unforgivable")) {
				late++
			}
		}})
		if !started || late > 0 {
			t.Errorf("wait %v: Path of Conflict seen: %v, buff active %v frames after it", wait, started, late)
		}
	}
}
