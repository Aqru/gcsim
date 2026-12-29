package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The first holder's buff works for the party, and the second
// holder's buff replaces it instead of adding up.
func TestBreezeborneRefrain(t *testing.T) {
	hit := func(c *core.Core, char int) {
		ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: char, AttackTag: attacks.AttackTagElementalArt}}
		c.Events.Emit(event.OnEnemyHit, c.Combat.Enemy(0), ae)
	}
	want := map[int]float64{99: 0, 106: 0.24, 400: 0.48, 1010: 0.48, 1030: 0}
	play(t, []member{
		{name: "fischl", weapon: "breezebornerefrain", refine: 1},
		{name: "diona", weapon: "breezebornerefrain", refine: 5},
		{name: "xiangling", weapon: "beginnersprotector"},
	}, "wait(1100);", opts{tick: func(c *core.Core) {
		switch c.F {
		case 95, 100, 105:
			hit(c, 0)
		case 300, 305, 310:
			hit(c, 1)
		}
		w, ok := want[c.F]
		if !ok {
			return
		}
		delete(want, c.F)
		for _, ch := range c.Player.Chars() {
			got := ch.ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct})
			if math.Abs(got-w) > 1e-9 {
				t.Errorf("frame %v, %v: stellar bonus %v, want %v", c.F, ch.Base.Key, got, w)
			}
		}
	}})
	if len(want) > 0 {
		t.Errorf("frames not reached: %v", want)
	}
}
