package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
)

// A second skill while Consummation is active refreshes it and must not start a second stack timer.
func TestCalamityQuellerOneStackTimer(t *testing.T) {
	first, casts, full, top := 0, 0, 0, 0.0
	play(t, []member{{name: "shenhe", cons: 6, weapon: "calamityqueller"}}, "shenhe skill, skill; wait(1100);", opts{
		setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnSkill, func(...any) {
				casts++
				if first == 0 {
					first = c.F
				}
			}, "test-skill")
		},
		tick: func(c *core.Core) {
			if first == 0 {
				return
			}
			atk := c.Player.ByIndex(0).Stat(attributes.ATKP)
			if atk > top+1e-9 {
				top, full = atk, c.F
			}
		},
	})
	if casts != 2 {
		t.Fatalf("skills: %v, want 2", casts)
	}
	// hitlag may delay the last stack, nothing may bring it forward
	if got := full - first; got < 360 || got > 380 {
		t.Errorf("last stack %v frames after the first skill, want about 360", got)
	}
}

// A skill on the very last frame of Consummation: the stacks start again.
func TestCalamityQuellerRecastOnLastFrame(t *testing.T) {
	for _, gap := range []int{1199, 1200, 1201} {
		atk, base := 0.0, 0.0
		play(t, []member{{name: "shenhe", weapon: "calamityqueller"}}, "wait(1700);", opts{seconds: 28, tick: func(c *core.Core) {
			ch := c.Player.ByIndex(0)
			switch c.F {
			case 1:
				base = ch.Stat(attributes.ATKP)
				c.Events.Emit(event.OnSkill)
			case 1 + gap:
				c.Events.Emit(event.OnSkill)
			case 1 + gap + 370:
				atk = ch.Stat(attributes.ATKP) - base
			}
		}})
		if want := 6 * 0.032; math.Abs(atk-want) > 1e-9 {
			t.Errorf("recast after %v frames: ATK +%.3f, want +%.3f", gap, atk, want)
		}
	}
}
