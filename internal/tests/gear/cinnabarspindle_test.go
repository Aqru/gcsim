package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// scriptedHits makes the first member land a bare hit of the given kind on the given frames.
func scriptedHits(at map[int]attacks.AttackTag) func(*core.Core) {
	return func(c *core.Core) {
		tag, ok := at[c.F]
		if !ok {
			return
		}
		c.QueueAttack(info.AttackInfo{
			ActorIndex: 0,
			Abil:       "Scripted",
			AttackTag:  tag,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			Mult:       1,
		}, combat.NewCircleHitOnTarget(c.Combat.PrimaryTarget(), nil, 1), 0, 0)
	}
}

func TestCinnabarSpindleCooldownStartsWithTheHit(t *testing.T) {
	art := attacks.AttackTagElementalArt
	r := play(t, []member{{name: "kaeya", weapon: "cinnabarspindle"}}, "wait(400);", opts{
		seconds: 6,
		tick:    scriptedHits(map[int]attacks.AttackTag{60: art, 64: art, 80: art, 153: art, 157: art, 200: art}),
	})
	hits := r.named("Scripted")
	want := []bool{true, true, false, true, true, false}
	if len(hits) != len(want) {
		t.Fatalf("hits: %v, want %v", len(hits), len(want))
	}
	for i, h := range hits {
		if got := h.Info.FlatDmg > 0; got != want[i] {
			t.Errorf("hit %v on frame %v: DEF bonus %v, want %v", i, h.SourceFrame, got, want[i])
		}
	}
}
