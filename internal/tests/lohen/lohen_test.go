// Package lohen checks his kit through whole sims: Joy, Will to Win, the special skill and constellations.
package lohen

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

const lohen = 0

// run plays script with Lohen (first), Bennett, Fischl and Barbara. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"lohen", "bennett", "fischl", "barbara"} {
		cn := "0"
		if c == "lohen" {
			cn = cons
		}
		weapon := map[string]string{"lohen": "beginnersprotector", "bennett": "dullblade", "barbara": "apprenticesnotes"}[c]
		if weapon == "" {
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 em=200 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=30 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive lohen;\n" + script)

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
		if atk.Info.ActorIndex == lohen {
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

// cond reads Lohen's conditions every frame
func cond(t *testing.T, c *core.Core, field string) float64 {
	t.Helper()
	v, err := c.Player.ByIndex(lohen).Condition([]string{field})
	if err != nil {
		t.Fatal(err)
	}
	switch v := v.(type) {
	case int:
		return float64(v)
	case float64:
		return v
	default:
		t.Fatalf("%v is %T", field, v)
		return 0
	}
}

const raid = "Etched Into Bone and Soul"

// Multipliers of talent level 10 from the 7.3 datamine. The mode uses the skill talent, High Spirits
// adds a level to it.
func TestMultipliers(t *testing.T) {
	r := run(t, "0", "lohen attack:5, attack, charge, burst;", nil)
	for abil, mults := range map[string][]float64{
		"Normal 0": {1.0673, 1.0673}, "Normal 1": {1.1157}, "Normal 2": {0.5025, 0.5025, 0.5025}, "Normal 3": {1.487},
		"Normal 4": {0.7286, 1.0929}, "Charge": {1.3022, 1.3022},
		"Manifest Judgment": {2.1384, 2.1384, 2.1384, 2.1384, 2.1384, 2.1384},
	} {
		hits := r.named(abil)
		if len(hits) != len(mults) {
			t.Errorf("%v: got %v hits, want %v", abil, len(hits), len(mults))
			continue
		}
		for i, h := range hits {
			near(t, abil, h.atk.Info.Mult, mults[i])
		}
	}

	r = run(t, "0", "lohen skill, attack:5, attack, charge, skill; wait(60);", nil)
	ratio := r.named("Normal 0 (M")[0].atk.Info.Mult / 1.6009 // level 11 to level 10
	if ratio < 1.05 || ratio > 1.1 {
		t.Errorf("level 11 is %v of level 10", ratio)
	}
	for abil, mults := range map[string][]float64{
		"Normal 1 (M": {1.6736}, "Normal 2 (M": {0.7537, 0.7537, 0.7537}, "Normal 3 (M": {2.2305},
		"Normal 4 (M": {1.0929, 1.6393}, "Charge (M": {1.9533, 1.9533}, raid: {1.08, 1.08, 1.08, 1.08},
	} {
		hits := r.named(abil)
		if len(hits) != len(mults) {
			t.Errorf("%v: got %v hits, want %v", abil, len(hits), len(mults))
			continue
		}
		for i, h := range hits {
			if got := h.atk.Info.Mult / mults[i]; math.Abs(got-ratio) > 0.02 {
				t.Errorf("%v: got %v of level 10, want %v", abil, got, ratio)
			}
			if h.atk.Info.Element != attributes.Cryo {
				t.Errorf("%v is %v", abil, h.atk.Info.Element)
			}
		}
	}
}

// 17 a hit, 6 hits are enough. No more than 3 special skills, 5 at C6, then no Joy.
func TestJoy(t *testing.T) {
	seen := map[float64]bool{}
	run(t, "0", "lohen attack:2, skill, attack:5; wait(30);", func(c *core.Core) { seen[cond(t, c, "joy")] = true })
	for _, v := range []float64{0, 17, 34, 51, 68, 85, 100} {
		if !seen[v] {
			t.Errorf("Joy was never %v: %v", v, seen)
		}
	}
	loop := "lohen skill; while .lohen.special-skills > 0 { if .lohen.joy >= 100 { lohen skill; } else { lohen attack; } } let j = 0; while j < 4 { lohen attack; j = j + 1; } wait(10);"
	last := -1.0
	r := run(t, "0", loop, func(c *core.Core) {
		if c.Player.ByIndex(lohen).StatusIsActive("lohen-masterstroke") {
			last = cond(t, c, "joy")
		}
	})
	if n := len(r.named(raid)); n != 3*4 {
		t.Errorf("got %v hits of special skills, want 3 skills of 4", n)
	}
	if last != 0 {
		t.Errorf("got %v Joy after the last special skill", last)
	}
}

// Will to Win of teammates: 1 for a weak hit, 20 from 1000% of his Base ATK, 60 more from 3000%
func TestWill(t *testing.T) {
	will := func(cons, script string) (most float64) {
		run(t, cons, script, func(c *core.Core) { most = max(most, cond(t, c, "will-to-win")) })
		return most
	}
	// Oz stays on the field
	weak := will("0", "fischl skill; lohen skill; wait(400);")
	if weak < 3 || weak > 12 {
		t.Errorf("got %v from Oz, want 1 a hit", weak)
	}
	near(t, "C1 from Oz", will("1", "fischl skill; lohen skill; wait(400);"), 5*weak)
	near(t, "alone", will("0", "lohen skill, attack:5; wait(200);"), 0)
}

// 0.4% DMG a point, and it is spent
func TestWillDMG(t *testing.T) {
	var used float64
	r := run(t, "0", "fischl skill; lohen skill, attack:5; wait(30); lohen skill; wait(60);", func(c *core.Core) {
		w := cond(t, c, "will-to-win")
		if w > 0 && used >= 0 {
			used = w
		}
	})
	hits := r.named(raid)
	if len(hits) != 4 {
		t.Fatalf("got %v hits", len(hits))
	}
	base := run(t, "0", "lohen skill, attack:5, skill; wait(60);", nil).named(raid)[0].atk.Info.Mult
	points := (hits[0].atk.Info.Mult/base - 1) / 0.004
	if points < 1 || math.Abs(points-math.Round(points)) > 1e-6 {
		t.Errorf("got %v points", points)
	}
}

// The mode is for 13s, ends when he leaves the field, and a burst adds 1.65s
func TestMode(t *testing.T) {
	length := func(cons, script string) (n int) {
		run(t, cons, script, func(c *core.Core) {
			if c.Player.ByIndex(lohen).StatusIsActive("lohen-masterstroke") {
				n++
			}
		})
		return n
	}
	near(t, "alone", float64(length("0", "lohen skill; wait(1000);")), 13*60+19)
	near(t, "with a burst", float64(length("0", "lohen skill, burst; wait(1000);")), 13*60+19+99)
	if n := length("0", "lohen skill; bennett attack; wait(1000);"); n > 60 {
		t.Errorf("%v frames after leaving the field", n)
	}
}

// Only for Cryo reactions of teammates in the mode
func TestA4(t *testing.T) {
	atk := func(script string, from int) (his, theirs float64) {
		run(t, "0", script, func(c *core.Core) {
			if c.F == 60 {
				ae := &info.AttackEvent{Info: info.AttackInfo{ActorIndex: from}}
				c.Events.Emit(event.OnMelt, c.Combat.PrimaryTarget(), ae)
			}
			his = max(his, c.Player.ByIndex(lohen).Stat(attributes.ATKP))
			theirs = max(theirs, c.Player.ByIndex(1).Stat(attributes.ATKP))
		})
		return his, theirs
	}
	for _, tc := range []struct {
		name, script string
		from         int
		want         float64
	}{
		{"Bennett in the mode", "lohen skill; wait(100);", 1, 0.15},
		{"Bennett out of the mode", "wait(100);", 1, 0},
		{"Lohen himself", "lohen skill; wait(100);", lohen, 0},
	} {
		his, theirs := atk(tc.script, tc.from)
		near(t, tc.name+", ATK of Lohen", his, tc.want)
		near(t, tc.name+", ATK of Bennett", theirs, tc.want)
	}
}

// Evilsbane Blade follows a special skill or a burst, once every 4s
func TestC2(t *testing.T) {
	var em float64
	r := run(t, "2", "lohen skill, attack:5; wait(20); lohen skill, attack:4; wait(60);", func(c *core.Core) {
		em = max(em, c.Player.ByIndex(1).Stat(attributes.EM))
	})
	blades := r.named("Evilsbane")
	if len(blades) != 1 {
		t.Fatalf("got %v blades", len(blades))
	}
	near(t, "mult", blades[0].atk.Info.Mult, 5)
	near(t, "EM of Bennett", em, 200+200)
	if n := len(run(t, "2", "lohen skill, burst, attack; wait(60);", nil).named("Evilsbane")); n != 1 {
		t.Errorf("got %v blades after a burst", n)
	}
	if n := len(run(t, "2", "lohen burst, attack; wait(60);", nil).named("Evilsbane")); n != 0 {
		t.Errorf("got %v blades out of the mode", n)
	}
}

// C4: a burst in the mode has the most Will to Win
func TestC4(t *testing.T) {
	r := run(t, "4", "lohen skill, burst; wait(200);", nil)
	plain := run(t, "4", "lohen burst; wait(200);", nil).named("Manifest")[0].atk.Info.Mult
	near(t, "Will to Win", r.named("Manifest")[0].atk.Info.Mult/plain, 1+0.004*300)
}

// C6: the first special skill in 7s gives full Joy back and keeps the Will, CRIT DMG is always there
func TestC6(t *testing.T) {
	r := run(t, "6", "lohen skill, attack:5; wait(20); lohen skill, skill; wait(100);", nil)
	hits := r.named(raid)
	if len(hits) != 8 {
		t.Fatalf("got %v hits, want 2 special skills", len(hits))
	}
	for _, h := range hits {
		near(t, "CRIT DMG", h.atk.Snapshot.Stats[attributes.CD], 0.5+0.384+1.75)
	}
	loop := "lohen skill; while .lohen.special-skills > 0 { if .lohen.joy >= 100 { lohen skill; } else { lohen attack; } } wait(100);"
	if n := len(run(t, "6", loop, nil).named(raid)); n != 5*4 {
		t.Errorf("got %v hits, want 5 special skills of 4", n)
	}
}
