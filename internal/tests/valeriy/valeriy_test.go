// Package valeriy checks his kit through whole sims: momentum, the cannon shot's buff and the shells.
package valeriy

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type hit struct {
	frame int
	atk   info.AttackEvent
}

type result struct {
	c    *core.Core
	hits []hit
	// Impact Momentum on every frame
	momentum []float64
}

const (
	valeriy = 0
	keqing  = 1
	danica  = 3
)

// run plays script with Valeriy (first), Keqing, Kaeya and Danica. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"valeriy", "keqing", "kaeya", "danica"} {
		cn, weapon := "0", "dullblade"
		switch c {
		case "valeriy":
			cn = cons
		case "danica":
			weapon = "wastergreatsword"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=40 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive valeriy;\n" + script)

	file := ast.NewFile()
	cfg, gcsl, err := simulator.Parse(file, sb.String())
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
	r := result{c: c}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		r.hits = append(r.hits, hit{c.F, *args[1].(*info.AttackEvent)})
	}, "test-hits")
	c.Events.Subscribe(event.OnTick, func(...any) {
		m, err := c.Player.Chars()[valeriy].Condition([]string{"momentum"})
		if err != nil {
			t.Fatal(err)
		}
		r.momentum = append(r.momentum, m.(float64))
		if tick != nil {
			tick(c)
		}
	}, "test-tick")
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r result) named(char int, prefix string) []hit {
	var out []hit
	for _, h := range r.hits {
		if h.atk.Info.ActorIndex == char && strings.HasPrefix(h.atk.Info.Abil, prefix) {
			out = append(out, h)
		}
	}
	return out
}

func (r result) maxMomentum() float64 {
	m := 0.0
	for _, v := range r.momentum {
		m = max(m, v)
	}
	return m
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("%v: got %v, want %v", what, got, want)
	}
}

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	r := run(t, "0", "valeriy attack:3; valeriy attack, charge; valeriy skill, burst, charge; wait(900);", nil)
	for abil, mult := range map[string]float64{
		"Normal 0":           0.6421,
		"Normal 1":           0.5797,
		"Normal 2":           0.8978,
		"Charge":             1.9822,
		"Direct-Fire Mortar": 4.1256,
		"Bastion Charge":     2.988,
		"Lightning Salvo":    2.4322,
		"Thunderburst Shell": 0.5674,
	} {
		hits := r.named(valeriy, abil)
		if len(hits) == 0 {
			t.Errorf("%v never hit", abil)
			continue
		}
		near(t, abil, hits[0].atk.Info.Mult, mult)
	}
	if got := len(r.named(valeriy, "Direct-Fire Mortar")); got != 1 {
		t.Errorf("one skill is enough for one cannon shot, got %v", got)
	}
}

func TestMomentum(t *testing.T) {
	for _, tc := range []struct {
		cons string
		want float64
	}{{"0", 40}, {"1", 100}, {"3", 100}, {"4", 130}} {
		near(t, "first skill at C"+tc.cons, run(t, tc.cons, "valeriy skill; wait(60);", nil).maxMomentum(), tc.want)
	}
	near(t, "two skills", run(t, "0", "valeriy skill; wait(600); valeriy skill; wait(60);", nil).maxMomentum(), 80)
}

// The skill and the burst lead straight into the cannon shot; without momentum a sword needs a Normal Attack first
func TestCannonFollowsSkill(t *testing.T) {
	r := run(t, "0", "valeriy skill, charge; wait(60);", nil)
	shots := r.named(valeriy, "Direct-Fire Mortar")
	if len(shots) != 1 {
		t.Fatalf("got %v shots", len(shots))
	}
	near(t, "momentum left", r.momentum[len(r.momentum)-1], 0)
}

func TestDirective(t *testing.T) {
	r := run(t, "0", "valeriy skill, charge; keqing skill; keqing attack:5, attack:5, attack:5;", nil)
	atk := r.c.Player.Chars()[valeriy].TotalAtk()
	hits := r.named(keqing, "Stellar Restoration")
	if len(hits) == 0 {
		t.Fatal("no Electro hits")
	}
	near(t, "bonus", hits[0].atk.Info.FlatDmg/atk, 0.43776+0.003*40)
	for _, h := range r.named(keqing, "N") {
		if h.atk.Info.Element == attributes.Physical && h.atk.Info.FlatDmg != 0 {
			t.Errorf("a physical hit got the bonus")
		}
	}
}

// In Radiance: Stellar-Conduct the bonus goes to Stellar-Conduct hits only
func TestDirectiveStellarConduct(t *testing.T) {
	r := run(t, "0", "kaeya skill; valeriy skill, charge; keqing skill; danica skill; wait(60); danica burst; wait(200);", nil)
	atk := r.c.Player.Chars()[valeriy].TotalAtk()
	found := false
	for _, h := range r.hits {
		direct := h.atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct
		if !direct && h.atk.Info.ActorIndex == danica && h.atk.Info.FlatDmg > 0 {
			t.Errorf("%v got the bonus", h.atk.Info.Abil)
		}
		if direct && h.atk.Info.FlatDmg > 0 {
			found = true
			near(t, h.atk.Info.Abil, h.atk.Info.FlatDmg/atk, 1.31328+0.009*40)
		}
	}
	if !found {
		t.Error("no Stellar-Conduct hit got the bonus")
	}
}

func TestDirectiveStacks(t *testing.T) {
	r := run(t, "0", "valeriy skill, charge; keqing burst, skill; wait(60); keqing skill, attack:5, attack:5, attack:5;", nil)
	n := 0
	for _, h := range r.hits {
		if h.atk.Info.ActorIndex == keqing && h.atk.Info.FlatDmg > 0 {
			n++
		}
	}
	if n != 15 {
		t.Errorf("got %v hits with the bonus, want 15", n)
	}
}

// A1 counts Electro hits of the active character, but never Valeriy's own
func TestA1(t *testing.T) {
	near(t, "Valeriy on field", run(t, "0", "valeriy skill, burst; wait(600); valeriy skill; wait(30);", nil).maxMomentum(), 80)

	r := run(t, "0", "valeriy burst; keqing skill; wait(60); keqing skill, burst; wait(600);", nil)
	hits := 0
	start := r.named(valeriy, "Lightning Salvo")[0].frame + 60
	for _, h := range r.hits {
		if h.atk.Info.ActorIndex == keqing && h.atk.Info.Element == attributes.Electro && h.frame > start {
			hits++
		}
	}
	near(t, "Keqing on field", r.maxMomentum(), min(float64(hits)*5, 80))

	for cons, limit := range map[string]float64{"0": 80, "4": 104} {
		r := run(t, cons, "valeriy burst; keqing skill; wait(100); keqing burst, skill; wait(20); while 1 { keqing attack:5; if .keqing.skill.ready { keqing skill; } }", nil)
		if got := r.maxMomentum(); got > limit+1e-6 {
			t.Errorf("C%v: got %v, limit %v", cons, got, limit)
		}
	}
}

// 7 salvos of 3 shells. Against one enemy a shell with nobody to aim at falls somewhere around.
func TestShells(t *testing.T) {
	r := run(t, "0", "valeriy burst; wait(1000);", nil)
	shells := r.named(valeriy, "Thunderburst Shell")
	if len(shells) < 9 || len(shells) > 21 {
		t.Errorf("got %v shell hits", len(shells))
	}
	first := r.named(valeriy, "Lightning Salvo")[0].frame
	if d := shells[0].frame - first; d < 60 || d > 90 {
		t.Errorf("first shell %v frames after the burst", d)
	}
	if d := shells[len(shells)-1].frame - first; d > 15*60 {
		t.Errorf("last shell %v frames after the burst", d)
	}
}

func TestC2(t *testing.T) {
	var base, full float64
	run(t, "2", "valeriy skill; wait(600); valeriy skill; wait(600); valeriy skill; wait(60);", func(c *core.Core) {
		s := c.Player.Shields.Get(shield.ValeriySkill)
		if s == nil {
			return
		}
		if base == 0 {
			base = s.CurrentHP()
		}
		full = max(full, s.CurrentHP())
		if c.F < 300 {
			near(t, "EM", c.Player.Chars()[keqing].Stat(attributes.EM), 100)
		}
	})
	// the first skill fills the bar with C1, the second one is all excess
	if full <= base {
		t.Errorf("excess momentum did not grow the shield: %v, %v", base, full)
	}
	r := run(t, "2", "wait(1);", nil)
	near(t, "excess", full-base, 20*0.08*r.c.Player.Chars()[valeriy].TotalAtk())
}

func TestC6(t *testing.T) {
	const script = "valeriy skill, burst, charge; keqing skill; wait(600);"
	base, c6 := run(t, "5", script, nil), run(t, "6", script, nil)
	for _, abil := range []string{"Direct-Fire Mortar", "Thunderburst Shell"} {
		a, b := base.named(valeriy, abil)[0].atk.Snapshot, c6.named(valeriy, abil)[0].atk.Snapshot
		near(t, abil, b.Stats[attributes.DmgP]-a.Stats[attributes.DmgP], 1)
	}
	a, b := base.named(keqing, "Stellar Restoration")[0].atk.Snapshot, c6.named(keqing, "Stellar Restoration")[0].atk.Snapshot
	near(t, "CRIT Rate against a marked enemy", b.Stats[attributes.CR]-a.Stats[attributes.CR], 0.1)
}
