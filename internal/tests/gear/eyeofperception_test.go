package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const eyeBolt = "Eye of Preception Proc"

func TestEyeOfPerception(t *testing.T) {
	t.Run("damage by refinement", func(t *testing.T) {
		for r, want := range []float64{2.4, 2.7, 3.0, 3.3, 3.6} {
			hits := play(t, []member{{name: "lisa", weapon: "eyeofperception", refine: r + 1}}, "lisa attack:20;", opts{}).named(eyeBolt)
			if len(hits) == 0 {
				t.Fatalf("R%v: no bolts", r+1)
			}
			if got := hits[0].Info.Mult; math.Abs(got-want) > 1e-9 {
				t.Errorf("R%v: multiplier %v, want %v", r+1, got, want)
			}
		}
	})

	t.Run("4 hits in a big group", func(t *testing.T) {
		// 3 m apart: the 0.6 m hit of a bolt touches one enemy only
		hits := play(t, []member{{name: "lisa", weapon: "eyeofperception"}}, "lisa attack:12;", opts{enemies: 6, spread: 3, seconds: 11}).named(eyeBolt)
		if len(hits) != 4 {
			t.Errorf("one bolt made %v hits, want 4", len(hits))
		}
	})

	t.Run("half of the attacks fire a bolt", func(t *testing.T) {
		// at R5 a bolt is ready again after 8 s: count the attacks that land while it is ready
		tries, procs := 0, 0
		readyAt := 0
		play(t, []member{{name: "lisa", weapon: "eyeofperception", refine: 5}}, "while 1 { lisa attack; }", opts{seconds: 1200, setup: func(c *core.Core) {
			c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
				ae := args[1].(*info.AttackEvent)
				switch {
				case ae.Info.Abil == eyeBolt:
					procs++
					readyAt = c.F - 10 + 8*60
				case ae.Info.AttackTag == attacks.AttackTagNormal && c.F >= readyAt:
					tries++
				}
			}, "test-tries")
		}})
		if procs < 50 {
			t.Fatalf("only %v bolts", procs)
		}
		if got := float64(procs) / float64(tries); got < 0.4 || got > 0.6 {
			t.Errorf("%v bolts from %v attacks (%.2f), want about half", procs, tries, got)
		}
	})
}
