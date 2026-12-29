// Package empyrean checks the Empyrean Sojourn set through whole sims.
package empyrean

import (
	"fmt"
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

// run returns Kaeya's ER and DMG bonus on the hits of each attack tag with count pieces of the set.
func run(t *testing.T, count int) (float64, map[attacks.AttackTag]float64) {
	t.Helper()
	file := ast.NewFile()
	cfg, gcsl, err := simulator.Parse(file, fmt.Sprintf(`kaeya char lvl=90/90 cons=0 talent=10,10,10;
kaeya add weapon="dullblade" refine=1 lvl=1/20;
kaeya add set="empyreansojourn" count=%d;
kaeya add stats atk=1000;
options iteration=1 duration=20 swap_delay=12;
target lvl=100 resist=0.1 radius=2 pos=0,2.4;
energy every interval=30,31 amount=20;
active kaeya;
kaeya attack, skill;
while !.kaeya.burst.ready { wait(1); }
kaeya burst, attack:3;
`, count))
	if err != nil {
		t.Fatal(err)
	}
	c, err := simulation.NewCore(1, false, cfg)
	if err != nil {
		t.Fatal(err)
	}
	ev, err := eval.NewEvaluator(file, gcsl, c)
	if err != nil {
		t.Fatal(err)
	}
	s, err := simulation.New(cfg, ev, c)
	if err != nil {
		t.Fatal(err)
	}
	bonus := map[attacks.AttackTag]float64{}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		bonus[atk.Info.AttackTag] = atk.Snapshot.Stats[attributes.DmgP]
	}, "empyrean-test")
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return c.Player.Chars()[0].Stat(attributes.ER), bonus
}

func TestEmpyreanSojourn(t *testing.T) {
	base, _ := run(t, 1)
	for _, tc := range []struct {
		count int
		bonus float64
	}{{2, 0}, {4, 0.25}} {
		er, bonus := run(t, tc.count)
		if math.Abs(er-base-0.2) > 1e-9 {
			t.Errorf("%d pieces: ER +%v, want +0.2", tc.count, er-base)
		}
		for tag, want := range map[attacks.AttackTag]float64{
			attacks.AttackTagNormal:         0,
			attacks.AttackTagElementalArt:   tc.bonus,
			attacks.AttackTagElementalBurst: tc.bonus,
		} {
			got, ok := bonus[tag]
			if !ok || math.Abs(got-want) > 1e-9 {
				t.Errorf("%d pieces, tag %v: bonus %v (hit: %v), want %v", tc.count, tag, got, ok, want)
			}
		}
	}
}
