package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The passive works on PlayStation only: off by default, on with passive=1.
func TestPredatorPassiveIsOptIn(t *testing.T) {
	last := func(params string) (float64, float64) {
		r := play(t, []member{{name: "aloy", weapon: "predator", params: params}}, "aloy aim; aloy aim; aloy aim;", opts{seconds: 10})
		if len(r.hits) != 3 {
			t.Fatalf("hits: %v, want 3 aimed shots", len(r.hits))
		}
		s := r.hits[2].Snapshot.Stats
		return s[attributes.DmgP], s[attributes.ATK]
	}
	offDmg, offAtk := last("")
	onDmg, onAtk := last("passive=1")
	if d := onDmg - offDmg; d < 0.199 || d > 0.201 {
		t.Errorf("dmg bonus: %v by default, %v with passive=1, want 0.2 apart", offDmg, onDmg)
	}
	if d := onAtk - offAtk; d < 65.9 || d > 66.1 {
		t.Errorf("flat atk: %v by default, %v with passive=1, want 66 apart", offAtk, onAtk)
	}
}
