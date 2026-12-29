package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
)

func TestHuntersPathStartsOnField(t *testing.T) {
	team := []member{
		{name: "ganyu", weapon: "hunterspath"},
		{name: "bennett", weapon: "dullblade"},
	}
	for _, tc := range []struct {
		name, script string
		want         bool
	}{
		{"on field", "ganyu aim[travel=10]; wait(60);", true},
		{"arrow lands after the swap", "ganyu aim[travel=90]; bennett attack:4;", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buffed := false
			r := play(t, team, tc.script, opts{tick: func(c *core.Core) {
				buffed = buffed || c.Player.ByIndex(0).StatusIsActive("hunterspath-tireless-hunt")
			}})
			if len(r.named("Frostflake")) == 0 {
				t.Fatal("no charged hits")
			}
			if buffed != tc.want {
				t.Errorf("Tireless Hunt: %v, want %v", buffed, tc.want)
			}
		})
	}
}
