package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func TestBalladOfTheBoundlessBlueStacksOnlyFromNormalAndCharged(t *testing.T) {
	na, ca, burst := attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagElementalBurst
	for name, x := range map[string]struct {
		at   map[int]attacks.AttackTag
		want float64 // bonus of the last hit
	}{
		"burst gives no stack":         {map[int]attacks.AttackTag{60: na, 90: burst, 120: burst, 150: na}, 0.08},
		"burst does not take the icd":  {map[int]attacks.AttackTag{60: burst, 65: na, 150: na}, 0.08},
		"two attacks give two stacks":  {map[int]attacks.AttackTag{60: na, 90: ca, 150: ca}, 0.12},
		"attacks 0.1s apart give one":  {map[int]attacks.AttackTag{60: na, 66: na, 150: na}, 0.08},
		"stacks are gone 6s after hit": {map[int]attacks.AttackTag{60: na, 300: burst, 430: na}, 0},
	} {
		r := play(t, []member{{name: "barbara", weapon: "balladoftheboundlessblue"}}, "wait(500);", opts{seconds: 9, tick: scriptedHits(x.at)})
		hits := r.named("Scripted")
		if len(hits) != len(x.at) {
			t.Fatalf("%v: hits %v, want %v", name, len(hits), len(x.at))
		}
		if got := hits[len(hits)-1].Snapshot.Stats[attributes.DmgP]; math.Abs(got-x.want) > 1e-6 {
			t.Errorf("%v: bonus %v, want %v", name, got, x.want)
		}
	}
}
