// Package mitya checks his kit through whole sims: beacons, the two cores and the field he carries.
package mitya

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/reactable"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type hit struct {
	frame int
	abil  string
	atk   info.AttackEvent
}

type result struct {
	c    *core.Core
	hits []hit
}

const (
	mitya = 0
)

// run plays script with Mitya (first), Kaeya, Fischl and Raiden. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"mitya", "kaeya", "fischl", "raiden"} {
		cn := "0"
		if c == "mitya" {
			cn = cons
		}
		weapon := map[string]string{"mitya": "apprenticesnotes", "kaeya": "dullblade", "raiden": "beginnersprotector"}[c]
		if weapon == "" {
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 em=200 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=30 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive mitya;\n" + script)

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
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex == mitya {
			r.hits = append(r.hits, hit{c.F, atk.Info.Abil, *atk})
		}
	}, "test-hits")
	if tick != nil {
		c.Events.Subscribe(event.OnTick, func(...any) { tick(c) }, "test-tick")
	}
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r result) named(prefix string) []hit {
	var out []hit
	for _, h := range r.hits {
		if strings.HasPrefix(h.abil, prefix) {
			out = append(out, h)
		}
	}
	return out
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("%v: got %v, want %v", what, got, want)
	}
}

// cond reads Mitya's conditions every frame
func cond(t *testing.T, c *core.Core, field string) int {
	t.Helper()
	v, err := c.Player.ByIndex(mitya).Condition([]string{field})
	if err != nil {
		t.Fatal(err)
	}
	return v.(int)
}

// gains are the frames at which the number of beacons grew
func gains(t *testing.T, cons, script string) (frames []int, most int, r result) {
	t.Helper()
	prev := 0
	r = run(t, cons, script, func(c *core.Core) {
		n := cond(t, c, "beacons")
		if n > prev {
			frames = append(frames, c.F)
		}
		prev, most = n, max(most, n)
	})
	return frames, most, r
}

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	steady := run(t, "0", "mitya attack:3, charge, burst, skill; wait(1200);", nil)
	overflow := run(t, "0", "mitya skill, burst; kaeya skill; fischl skill; kaeya burst; wait(1700);", nil)
	overload := run(t, "0", "mitya burst, skill[hold=1], charge;", nil)
	for _, tc := range []struct {
		r    result
		abil string
		mult float64
		em   bool
	}{
		{steady, "Normal 0", 1.0584, false},
		{steady, "Normal 1", 0.8694, false},
		{steady, "Normal 2", 1.2424, false},
		{steady, "Charge", 2.4638, false},
		{steady, "Burst", 6.0048, false},
		{steady, "Skill (Press)", 1.633, false},
		{steady, "Skill Pulse", 1.296, false},
		{overflow, "Beacon Consumption", 1.44, true},
		{overload, "Skill (Hold)", 2.3328, false},
		{overload, "Special Charge", 3.024, false},
		{overload, "Special Charge (Stellar-Conduct)", 4.032, true},
	} {
		var hits []hit
		for _, h := range tc.r.named(tc.abil) {
			if h.abil == tc.abil || tc.em && tc.abil != "Special Charge" {
				hits = append(hits, h)
			}
		}
		if len(hits) == 0 {
			t.Errorf("%v: no hits", tc.abil)
			continue
		}
		near(t, tc.abil, hits[0].atk.Info.Mult, tc.mult)
		if hits[0].atk.Info.UseEM != tc.em {
			t.Errorf("%v: UseEM %v", tc.abil, hits[0].atk.Info.UseEM)
		}
	}
	b := steady.named("Burst")[0]
	near(t, "Burst EM", b.atk.Info.FlatDmg/12.0096, steady.c.Player.ByIndex(mitya).Stat(attributes.EM))
}

// One reaction gives 3s of charging, a beacon every 1.5s; with A1 and the Overloaded core 6s.
func TestBeaconsFromReaction(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		want         int
	}{
		{"no core", "kaeya skill; mitya attack; wait(600);", 2},
		{"overloaded", "mitya skill[hold=1]; kaeya skill; mitya attack; wait(600);", 4},
	} {
		at, _, r := gains(t, "0", tc.script)
		if len(at) != tc.want {
			t.Fatalf("%v: beacons at %v, want %v", tc.name, at, tc.want)
		}
		for i := 1; i < len(at); i++ {
			if at[i]-at[i-1] != 90 {
				t.Errorf("%v: beacons at %v, want every 90", tc.name, at)
			}
		}
		_ = r
	}
}

// Beacons last 10s with A4 and take the field with them; the reaction itself doesn't make one.
func TestFieldCarried(t *testing.T) {
	var first, last, beacon int
	run(t, "0", "mitya burst; wait(1500);", func(c *core.Core) {
		if beacon == 0 && cond(t, c, "beacons") > 0 {
			beacon = c.F
		}
		if c.Player.ByIndex(mitya).StatusIsActive(reactable.PolestarFieldKey) {
			if first == 0 {
				first = c.F
			}
			last = c.F
		}
	})
	if first == 0 || first-beacon > 1 {
		t.Errorf("field from %v, first beacon at %v", first, beacon)
	}
	// refreshed every 4s for 4s, so it outlives the 10s by less than one refresh
	if d := last - beacon; d < 600 || d > 600+18+240 {
		t.Errorf("field lasted %v frames", d)
	}
}

// The Steady State core detonates its beacons when it ends, but not when its state is changed.
func TestDetonation(t *testing.T) {
	r := run(t, "0", "mitya skill; wait(1200); mitya burst; wait(500);", nil)
	d := r.named("Beacon Detonation")
	if len(d) != 1 {
		t.Fatalf("%v detonations, want 1", len(d))
	}
	near(t, "3 beacons", d[0].atk.Info.Mult, 3*1.656)

	r = run(t, "0", "mitya skill, burst, skill[recast=1]; wait(120); mitya charge; wait(600);", nil)
	if n := len(r.named("Beacon Detonation")); n != 0 {
		t.Errorf("%v detonations after a change of state", n)
	}
	if n := len(r.named("Special Charge (Stellar")); n != 3 {
		t.Errorf("%v beacons consumed by the special CA, want 3", n)
	}
}

func TestSpecialChargeNeedsBeacons(t *testing.T) {
	r := run(t, "0", "mitya skill[hold=1], charge;", nil)
	if len(r.named("Special Charge")) != 0 || len(r.named("Charge")) != 1 {
		t.Error("the special CA was used without beacons")
	}
}

func TestA1EM(t *testing.T) {
	base, with := 0.0, 0.0
	run(t, "0", "mitya burst; wait(30); mitya skill;", func(c *core.Core) {
		if cond(t, c, "beacons") != 3 {
			return
		}
		em := c.Player.ByIndex(1).Stat(attributes.EM)
		if cond(t, c, "core") == 1 {
			with = em
		} else {
			base = em
		}
	})
	near(t, "A1", with-base, 90)
}

func TestC1(t *testing.T) {
	_, most, r := gains(t, "1", "mitya burst; wait(60); mitya skill; kaeya skill; mitya attack; wait(300);")
	if most != 5 {
		t.Errorf("at most %v beacons, want 5", most)
	}
	if len(r.named("Beacon Consumption")) == 0 {
		t.Error("no beacon over the maximum was consumed")
	}
}

// C4 counts consumed beacons, not created ones
func TestC4(t *testing.T) {
	r := run(t, "4", "mitya burst; wait(300);", nil)
	if len(r.named("Mitya C4")) != 0 {
		t.Error("C4 without consuming")
	}
	r = run(t, "4", "mitya burst; wait(60); mitya skill[hold=1]; kaeya skill; mitya attack; wait(200); mitya charge;", nil)
	used := len(r.named("Special Charge (Stellar"))
	if got := len(r.named("Mitya C4")); used < 5 || got != used/5 {
		t.Errorf("%v C4 hits for %v beacons", got, used)
	}
}

func TestC6(t *testing.T) {
	r := run(t, "6", "mitya skill; wait(1200); mitya burst; wait(500);", nil)
	near(t, "pulse", r.named("Skill Pulse")[0].atk.Info.Mult, 1.53*1.15) // level 13 with C3
	near(t, "elevation", r.named("Beacon Detonation")[0].atk.Info.Elevation, 0.2)
}

// Mitya has 100 EM of his own. The pipeline doesn't read it from the 7.3 datamine, so it's easy to lose.
func TestInnateEM(t *testing.T) {
	r := run(t, "0", "mitya attack;", nil)
	near(t, "EM", r.c.Player.ByIndex(mitya).Stat(attributes.EM), 100+200)
}
