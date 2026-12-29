package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// firstPleromaBuff checks the bonus of makhairaaquamarine, wanderingevenstar and xiphosmoonlight on frame 1:
// it counts EM from the holder's own set.
func firstPleromaBuff(t *testing.T, holder, weapon string, buff attributes.Stat, perEM float64) {
	t.Helper()
	for _, set := range []string{"", "nightoftheskysunveiling", "aubade"} {
		team := []member{
			{name: holder, weapon: weapon, refine: 5, set: set, stats: "em=100"},
			{name: "ganyu", weapon: "huntersbow"},
		}
		checked := false
		play(t, team, holder+" attack;", opts{seconds: 2, tick: func(c *core.Core) {
			if checked {
				return
			}
			checked = true
			h, ally := c.Player.Chars()[0], c.Player.Chars()[1]
			want := perEM * h.NonExtraStat(attributes.EM)
			if got := h.Stat(buff) - h.NonExtraStat(buff); math.Abs(got-want) > 1e-6 {
				t.Errorf("%v, set %q: holder bonus %v, want %v", weapon, set, got, want)
			}
			if got := ally.Stat(buff) - ally.NonExtraStat(buff); math.Abs(got-0.3*want) > 1e-6 {
				t.Errorf("%v, set %q: ally bonus %v, want %v", weapon, set, got, 0.3*want)
			}
		}})
		if !checked {
			t.Fatal("no frame was checked")
		}
	}
}

func TestMakhairaAquamarineFirstBuff(t *testing.T) {
	firstPleromaBuff(t, "chongyun", "makhairaaquamarine", attributes.ATK, 0.48)
}
