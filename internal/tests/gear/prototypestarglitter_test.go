package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// Prototype Starglitter raises the DMG of normal and charged attacks, 16% per skill at R5, two stacks at most.
func TestPrototypeStarglitterIsDamageBonus(t *testing.T) {
	play1 := func(refine int, script string) run {
		return play(t, []member{{name: "rosaria", weapon: "prototypestarglitter", refine: refine}}, script, opts{})
	}
	check := func(r run, tag attacks.AttackTag, want float64) {
		t.Helper()
		n := 0
		atk := play1(1, "rosaria attack, charge;").hits[0].Snapshot.Stats[attributes.ATKP]
		for _, h := range r.hits {
			if h.Info.AttackTag != tag {
				continue
			}
			n++
			if got := h.Snapshot.Stats[attributes.DmgP]; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v: dmg bonus %v, want %v", h.Info.Abil, got, want)
			}
			if got := h.Snapshot.Stats[attributes.ATKP]; math.Abs(got-atk) > 1e-9 {
				t.Errorf("%v: atk%% %v, want %v", h.Info.Abil, got, atk)
			}
		}
		if n == 0 {
			t.Errorf("no hits with tag %v", tag)
		}
	}
	one := play1(5, "rosaria skill, attack, charge;")
	check(one, attacks.AttackTagNormal, 0.16)
	check(one, attacks.AttackTagExtra, 0.16)
	check(one, attacks.AttackTagElementalArt, 0)
	three := play1(1, "rosaria skill; wait(330); rosaria skill; wait(330); rosaria skill, attack;")
	check(three, attacks.AttackTagNormal, 0.16)
	expired := play1(5, "rosaria skill; wait(760); rosaria attack;")
	check(expired, attacks.AttackTagNormal, 0)
}
