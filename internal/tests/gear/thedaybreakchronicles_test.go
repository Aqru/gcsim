package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func TestDaybreakChroniclesStacks(t *testing.T) {
	const na, skill, burst = attacks.AttackTagNormal, attacks.AttackTagElementalArt, attacks.AttackTagElementalBurst
	bow := member{name: "fischl", weapon: "thedaybreakchronicles"}
	// the starting 6 stacks are gone at frame 360, then the weapon keeps losing one at 420, 480, ...
	hits := map[int]attacks.AttackTag{430: na, 433: na, 436: na, 439: skill}
	for name, tc := range map[string]struct {
		ally member
		want map[int][3]int // frame -> stacks of normal, skill, burst
	}{
		"no hexerei": {
			ally: member{name: "xiangling", weapon: "whitetassel"},
			want: map[int][3]int{
				200: {3, 3, 3},
				425: {0, 0, 0},
				432: {1, 0, 0}, // three enemies, one stack
				435: {1, 0, 0},
				438: {2, 0, 0}, // the hit at 433 is in the 0.1s cooldown, the one at 436 is not
				441: {2, 1, 0}, // each type has its own cooldown
				485: {1, 0, 0}, // the hits did not move the timer
				545: {0, 0, 0},
			},
		},
		"hexerei": {
			ally: member{name: "mona", weapon: "apprenticesnotes"},
			want: map[int][3]int{
				425: {0, 0, 0},
				432: {2, 2, 2},
				435: {2, 2, 2},
				438: {4, 4, 4},
				441: {4, 4, 4}, // one cooldown for all types
				485: {3, 3, 3},
				545: {2, 2, 2},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			checked := 0
			play(t, []member{bow, tc.ally}, "fischl attack; wait(600);", opts{enemies: 3, seconds: 11, tick: func(c *core.Core) {
				char := c.Player.Chars()[0]
				if tag, ok := hits[c.F]; ok {
					c.QueueAttack(info.AttackInfo{ActorIndex: 0, Abil: "test", AttackTag: tag, Element: attributes.Physical, Mult: 1},
						combat.NewCircleHitOnTarget(info.Point{}, nil, 10), 0, 0)
				}
				want, ok := tc.want[c.F]
				if !ok {
					return
				}
				checked++
				var got [3]int
				for i, tag := range []attacks.AttackTag{na, skill, burst} {
					atk := &info.AttackEvent{Info: info.AttackInfo{AttackTag: tag}}
					char.ApplyAttackMods(atk, c.Combat.Enemy(0))
					got[i] = int(math.Round(atk.Snapshot.Stats[attributes.DmgP] / 0.1))
				}
				if got != want {
					t.Errorf("frame %v: stacks %v, want %v", c.F, got, want)
				}
			}})
			if checked != len(tc.want) {
				t.Errorf("checked %v frames, want %v", checked, len(tc.want))
			}
		})
	}
}
