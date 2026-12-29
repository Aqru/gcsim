package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

func TestStarcallersWatchSecondHolderKeepsFullDuration(t *testing.T) {
	const second = 1 // lanyan
	started, buffed := 0, 0
	play(t, []member{{name: "citlali", weapon: "starcallerswatch"}, {name: "lanyan", weapon: "starcallerswatch"}},
		"citlali skill; wait(180); lanyan skill; wait(1200);", opts{tick: func(c *core.Core) {
			if started == 0 && c.Player.ByIndex(second).StatusIsActive("starcallerswatch-icd") {
				started = c.F
			}
			if started > 0 && attackDmg(c, second) > 0 {
				buffed++
			}
		}})
	if started == 0 || buffed < 15*60-1 || buffed > 15*60+30 {
		t.Errorf("Mirror of Night of the second holder (from frame %v) lasts %v frames, want 900", started, buffed)
	}
}
