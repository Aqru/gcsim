package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The team bonuses of two holders do not add up: the latest one replaces the other.
func TestTorrentsOfSpringTwoHolders(t *testing.T) {
	team := []member{
		{name: "fischl", weapon: "huntersbow"},
		{name: "beidou", weapon: "torrentsofspring", refine: 5},
		{name: "dori", weapon: "torrentsofspring", refine: 1},
	}
	play(t, team, "wait(400);", opts{
		seconds: 7,
		tick: func(c *core.Core) {
			target := c.Combat.Enemy(0)
			hit := func(char int) {
				c.Events.Emit(event.OnEnemyHit, target, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: char, Element: attributes.Electro}})
			}
			react := func(char int) {
				c.Events.Emit(event.OnStellarConduct, target, &info.AttackEvent{Info: info.AttackInfo{ActorIndex: char}})
			}
			want := 0.0
			switch c.F {
			case 10:
				hit(1)
				want = 0.4
			case 20:
				hit(2)
				want = 0.2
			case 30: // the enhancement of the first holder brings his bonus back
				react(1)
				want = 0.8
			case 40:
				hit(2)
				want = 0.2
			case 50:
				react(2)
				want = 0.4
			case 60:
				hit(1)
				want = 0.8
			default:
				return
			}
			got := c.Player.ActiveChar().ReactBonus(info.AttackInfo{AttackTag: attacks.AttackTagDirectStellarConduct})
			if math.Abs(got-want) > 1e-9 {
				t.Errorf("frame %v: bonus %v, want %v", c.F, got, want)
			}
		},
	})
}
