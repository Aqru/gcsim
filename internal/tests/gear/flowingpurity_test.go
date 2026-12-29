package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Two bonds are cleared by one heal: the second bonus counts each of them once and does not change
// when the next skill grants a new bond.
func TestFlowingPurityBonusIsFixedAtClear(t *testing.T) {
	var want, cleared, afterSkill float64
	skills, healed, skillFrame := 0, false, 0
	play(t, []member{{name: "sucrose", weapon: "flowingpurity", refine: 5}},
		"wait(1); sucrose skill; wait(860); sucrose skill; wait(700); sucrose skill; wait(60);", opts{
			seconds: 60,
			setup: func(c *core.Core) {
				c.Events.Subscribe(event.OnSkill, func(...any) { skills, skillFrame = skills+1, c.F }, "test-skill")
			},
			tick: func(c *core.Core) {
				char := c.Player.ByIndex(0)
				switch {
				case skills == 2 && !healed && c.F == skillFrame+60:
					healed = true
					bond := 0.24 * char.MaxHP()
					want = 0.16 + 2*bond/1000*0.04
					c.Player.Heal(info.HealInfo{Caller: 0, Target: 0, Message: "test", Src: 3 * bond})
					cleared = char.Stat(attributes.PyroP)
				case skills == 3 && c.F == skillFrame+10:
					afterSkill = char.Stat(attributes.PyroP)
				}
			},
		})
	if !healed || skills != 3 {
		t.Fatalf("skills: %v, healed: %v", skills, healed)
	}
	if math.Abs(cleared-want) > 1e-4 {
		t.Errorf("after the clear: %.4f, want %.4f", cleared, want)
	}
	if math.Abs(afterSkill-want) > 1e-4 {
		t.Errorf("after the next skill: %.4f, want %.4f", afterSkill, want)
	}
}
