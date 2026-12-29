package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// ATK from Max HP is an "extra" stat: bonuses based on ATK without such conversions do not see it.
func TestJadecutterATKIsExtra(t *testing.T) {
	r := play(t, []member{{name: "kuki", weapon: "primordialjadecutter", refine: 5}}, "kuki attack;", opts{})
	ch := r.c.Player.Chars()[0]
	all := ch.SelectStat(false, attributes.BaseATK, attributes.ATKP, attributes.ATK)
	plain := ch.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK)
	if got, want := all.TotalATK()-plain.TotalATK(), 0.024*ch.MaxHP(); math.Abs(got-want) > 1e-6 {
		t.Errorf("extra ATK %v, want %v", got, want)
	}
}
