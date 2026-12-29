package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The enemy check runs 1s after the swap in and is applied 0.8s later, also when the holder has left the field.
func TestDeathmatchAppliesCheckOffField(t *testing.T) {
	team := []member{
		{name: "bennett", weapon: "dullblade"},
		{name: "xiangling", weapon: "deathmatch"},
	}
	for _, tc := range []struct {
		enemies int
		def     float64
	}{{1, 0}, {2, 0.16}} {
		var def float64
		play(t, team, "wait(120); xiangling swap; wait(65); bennett swap; wait(120);", opts{
			enemies: tc.enemies, spread: 2, seconds: 6,
			tick: func(c *core.Core) { def = c.Player.Chars()[1].Stat(attributes.DEFP) },
		})
		if def < tc.def-1e-9 || def > tc.def+1e-9 {
			t.Errorf("%v enemies: DEF bonus %v after the swap, want %v", tc.enemies, def, tc.def)
		}
	}
}
