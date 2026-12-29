package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// ATK from Energy Recharge is an "extra" stat: bonuses based on ATK without such conversions do not see it.
func TestEngulfingLightningATKIsExtra(t *testing.T) {
	r := play(t, []member{{name: "xiangling", weapon: "engulfinglightning", refine: 1, stats: "er=1"}}, "xiangling attack;", opts{})
	ch := r.c.Player.Chars()[0]
	all := ch.SelectStat(false, attributes.BaseATK, attributes.ATKP, attributes.ATK)
	plain := ch.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK)
	base := ch.SelectStat(false, attributes.BaseATK).TotalATK()
	if got, want := (all.TotalATK()-plain.TotalATK())/base, 0.28*(ch.NonExtraStat(attributes.ER)-1); math.Abs(got-want) > 1e-6 {
		t.Errorf("extra ATK %v of base, want %v", got, want)
	}
}
