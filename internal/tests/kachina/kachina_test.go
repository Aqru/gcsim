// Package kachina checks her kit through whole sims: Turbo Twirly on its own and ridden, and the constellations.
package kachina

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
	atk   info.AttackEvent
}

type result struct {
	c    *core.Core
	hits []hit
	// Nightsoul points on every frame
	points []float64
}

const (
	kachina = 0
	xilonen = 1
)

// run plays script with Kachina (first), Xilonen, Fischl and Diona. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"kachina", "xilonen", "fischl", "diona"} {
		cn, weapon := "0", "huntersbow"
		switch c {
		case "kachina":
			cn, weapon = cons, "beginnersprotector"
		case "xilonen":
			weapon = "dullblade"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats def=1000 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=40 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive kachina;\n" + script)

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
		m, err := c.Player.Chars()[kachina].Condition([]string{"nightsoul", "points"})
		if err != nil {
			t.Fatal(err)
		}
		r.points = append(r.points, m.(float64))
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

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3 {
		t.Errorf("%v: got %v, want %v", what, got, want)
	}
}

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	r := run(t, "0", "kachina attack:4; kachina attack, charge; kachina burst; kachina skill[hold=1], attack:2, skill[recast=1]; wait(200);", nil)
	for abil, mult := range map[string]float64{
		"Normal 0":                   0.9765,
		"Normal 1":                   0.5449,
		"Normal 2":                   1.3922,
		"Normal 3":                   1.5308,
		"Charge":                     2.227,
		"Turbo Twirly (Mounted)":     1.5797,
		"Turbo Twirly (Independent)": 1.1477,
		"Time to Get Serious!":       6.9264,
	} {
		hits := r.named(kachina, abil)
		if len(hits) == 0 {
			t.Errorf("%v never hit", abil)
			continue
		}
		near(t, abil, hits[0].atk.Info.Mult, mult)
	}
}

// On its own Turbo Twirly slams 6 times, one slam every 2s, and keeps working off field
func TestIndependent(t *testing.T) {
	r := run(t, "0", "kachina skill; xilonen attack; wait(1100);", nil)
	hits := r.named(kachina, "Turbo Twirly (Independent)")
	if len(hits) != 6 {
		t.Fatalf("got %v slams, want 6", len(hits))
	}
	for i := 1; i < len(hits); i++ {
		if d := hits[i].frame - hits[i-1].frame; d != 120 {
			t.Errorf("slam %v came after %v frames", i, d)
		}
	}
	near(t, "points left", r.points[len(r.points)-1], 0)
	near(t, "A4", hits[0].atk.Info.FlatDmg, 0.2*r.c.Player.Chars()[kachina].TotalDef(false))
}

// Riding costs 60 points in 13s, a mounted attack costs 10
func TestMounted(t *testing.T) {
	r := run(t, "0", "kachina skill[hold=1]; wait(900);", nil)
	ride := 0
	for _, p := range r.points {
		if p > 0 {
			ride++
		}
	}
	if ride < 13*60-20 || ride > 13*60+20 {
		t.Errorf("riding lasts %v frames, want about 780", ride)
	}

	r = run(t, "0", "kachina skill[hold=1], attack:4; xilonen attack; wait(900);", nil)
	if n := len(r.named(kachina, "Turbo Twirly (Mounted)")); n != 4 {
		t.Errorf("got %v mounted hits, want 4", n)
	}
	// 60 - 40 for the attacks - a few points for riding between them; what is left goes on without her
	if n := len(r.named(kachina, "Turbo Twirly (Independent)")); n != 2 {
		t.Errorf("got %v slams after swapping out, want 2", n)
	}
}

func TestRecast(t *testing.T) {
	r := run(t, "0", "kachina skill; wait(60); kachina skill[recast=1], attack, skill[recast=1]; xilonen attack; wait(600);", nil)
	if n := len(r.named(kachina, "Turbo Twirly (Mounted)")); n != 1 {
		t.Errorf("got %v mounted hits, want 1", n)
	}
	if n := len(r.named(kachina, "Turbo Twirly (Independent)")); n < 4 || n > 5 {
		t.Errorf("got %v slams, want 4 or 5", n)
	}
	// the skill itself waits for its CD
	r = run(t, "0", "kachina skill; wait(10); kachina skill; wait(300);", nil)
	starts := 0
	for i := 1; i < len(r.points); i++ {
		if r.points[i]-r.points[i-1] == 60 {
			starts++
		}
	}
	if starts != 2 {
		t.Errorf("got %v casts, want 2", starts)
	}
}

// A1 is Kachina's own Geo DMG Bonus
func TestA1(t *testing.T) {
	r := run(t, "0", "xilonen skill, attack; kachina skill; wait(300);", nil)
	hits := r.named(kachina, "Turbo Twirly")
	if len(hits) == 0 {
		t.Fatal("no slams")
	}
	base := run(t, "0", "kachina skill; wait(300);", nil).named(kachina, "Turbo Twirly")
	near(t, "Geo DMG Bonus", hits[0].atk.Snapshot.Stats[attributes.GeoP]-base[0].atk.Snapshot.Stats[attributes.GeoP], 0.2)
}

func TestC2(t *testing.T) {
	r := run(t, "2", "kachina burst; wait(600);", nil)
	if n := len(r.named(kachina, "Turbo Twirly (Independent)")); n != 2 {
		t.Errorf("got %v slams from the burst alone, want 2", n)
	}
	if n := len(run(t, "0", "kachina burst; wait(600);", nil).named(kachina, "Turbo Twirly")); n != 0 {
		t.Errorf("got %v slams without C2", n)
	}
	r = run(t, "2", "kachina skill; wait(400); kachina burst; xilonen attack; wait(1100);", nil)
	if n := len(r.named(kachina, "Turbo Twirly (Independent)")); n != 8 {
		t.Errorf("got %v slams with 20 more points, want 8", n)
	}
}

func TestC4(t *testing.T) {
	seen := false
	run(t, "4", "kachina burst; wait(100); xilonen attack; wait(100); fischl attack; wait(900);", func(c *core.Core) {
		if c.F > 340 && c.F < 400 { // a swap gets the bonus with the next tick
			seen = true
			near(t, "DEF of the active character", c.Player.ActiveChar().Stat(attributes.DEFP)-c.Player.Chars()[3].Stat(attributes.DEFP), 0.08)
		}
	})
	if !seen {
		t.Error("the sim is too short")
	}
}

func TestC6(t *testing.T) {
	r := run(t, "6", "diona skill; wait(1200);", nil)
	if n := len(r.named(kachina, "This Time")); n != 1 {
		t.Errorf("got %v hits for one expired shield, want 1", n)
	}
}
