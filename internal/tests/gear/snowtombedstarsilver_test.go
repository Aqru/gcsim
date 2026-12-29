package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// The Everfrost Icicle falls 0.4s after the hit that forms it and picks 140% or 360% ATK (R5) for
// every opponent by the Cryo that opponent has at that moment.
func TestSnowTombedStarsilver(t *testing.T) {
	const abil = "Starsilver Proc"
	for _, cryo := range [][]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		var formed int
		var frames []int
		var mults []float64
		setup := func(c *core.Core) {
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				ae := args[1].(*info.AttackEvent)
				if ae.Info.Abil == abil {
					frames = append(frames, c.F)
					mults = append(mults, ae.Info.Mult)
					return
				}
				if formed > 0 {
					return
				}
				formed = c.F
				// only now, so the opponents had no Cryo when the icicle was formed
				c.Tasks.Add(func() {
					for i, e := range c.Combat.Enemies() {
						if cryo[i] {
							e.(*enemy.Enemy).AttachOrRefill(&info.AttackEvent{
								Info: info.AttackInfo{Element: attributes.Cryo, Durability: 25},
							})
						}
					}
				}, 10)
			}, "test-icicle")
		}
		play(t, []member{{name: "xinyan", weapon: "snowtombedstarsilver", refine: 5}}, "xinyan attack;", opts{enemies: 2, spread: 2, seconds: 3, setup: setup})
		if len(mults) != 2 {
			t.Fatalf("cryo %v: icicle hit %v opponents, want 2", cryo, len(mults))
		}
		for i, got := range mults {
			want := 1.4
			if cryo[i] {
				want = 3.6
			}
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("cryo %v: opponent %v took %.2f of ATK, want %.2f", cryo, i, got, want)
			}
			if d := frames[i] - formed; d < 23 || d > 25 {
				t.Errorf("cryo %v: icicle landed %v frames after the hit, want 24", cryo, d)
			}
		}
	}
}
