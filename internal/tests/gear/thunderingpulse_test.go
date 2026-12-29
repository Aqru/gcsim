package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// ATK% is a plain stat, so TotalAtk sees it; hits must not get it twice, and only normals get the emblem bonus.
func TestThunderingPulseATKIsAStat(t *testing.T) {
	r := play(t, []member{{name: "fischl", weapon: "thunderingpulse", refine: 5}}, "fischl skill, attack:5;", opts{
		tick: func(c *core.Core) { c.Player.Chars()[0].Energy = 0 },
	})
	ch := r.c.Player.Chars()[0]
	if got := ch.Stat(attributes.ATKP); math.Abs(got-0.4-ch.BaseStats[attributes.ATKP]) > 1e-6 {
		t.Errorf("ATK%% %v over base %v, want +0.4", got, ch.BaseStats[attributes.ATKP])
	}
	best := 0.0
	for _, h := range r.hits {
		if got := h.Snapshot.Stats[attributes.ATKP] - ch.BaseStats[attributes.ATKP]; math.Abs(got-0.4) > 1e-6 {
			t.Errorf("%v: ATK%% +%v, want +0.4", h.Info.Abil, got)
		}
		dmg := h.Snapshot.Stats[attributes.DmgP]
		if len(h.Info.Abil) >= 6 && h.Info.Abil[:6] == "Normal" {
			best = max(best, dmg)
		} else if dmg != 0 {
			t.Errorf("%v: DMG bonus %v, want 0", h.Info.Abil, dmg)
		}
	}
	if math.Abs(best-0.8) > 1e-6 {
		t.Errorf("best normal bonus %v, want 0.8", best)
	}
}
