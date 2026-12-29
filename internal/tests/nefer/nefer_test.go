// Package nefer checks her kit through whole sims: Phantasm Performance, Slither, Veil of Falsehood and the
// constellations.
package nefer

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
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

type state struct {
	veil, phantasm, dew int
	dance, shred        bool
	em, stam            float64
}

type result struct {
	c     *core.Core
	hits  []hit
	ticks []state
	uses  []int // frames of Nefer's charged attacks
}

const nefer = 0

// the second moonsign comes from Lauma
const (
	ascendant = "lauma"
	nascent   = "nahida"
)

// run plays script with Nefer (first), partner, Xingqiu and Fischl.
func run(t *testing.T, cons, partner, script string) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"nefer", partner, "xingqiu", "fischl"} {
		cn, weapon := "0", "apprenticesnotes"
		switch c {
		case "nefer":
			cn = cons
		case "xingqiu":
			weapon = "dullblade"
		case "fischl":
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats em=100 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=30 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive nefer;\n" + script)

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
	c.Events.Subscribe(event.OnActionExec, func(args ...any) {
		if args[0].(int) == nefer && args[1].(action.Action) == action.ActionCharge {
			r.uses = append(r.uses, c.F)
		}
	}, "test-uses")
	c.Events.Subscribe(event.OnTick, func(...any) {
		char := c.Player.Chars()[nefer]
		get := func(f string) any {
			v, err := char.Condition([]string{f})
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		r.ticks = append(r.ticks, state{
			veil: get("veil").(int), phantasm: get("phantasm").(int), dance: get("shadow-dance").(bool),
			shred: c.Combat.Enemy(0).(info.Enemy).ResistModIsActive("nefer-c4-shred"),
			dew:   c.Player.Dew(), em: char.Stat(attributes.EM), stam: c.Player.Stam,
		})
	}, "test-tick")
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r result) named(prefix string) []hit {
	var out []hit
	for _, h := range r.hits {
		if h.atk.Info.ActorIndex == nefer && strings.HasPrefix(h.atk.Info.Abil, prefix) {
			out = append(out, h)
		}
	}
	return out
}

func (r result) max(f func(state) float64) float64 {
	m := math.Inf(-1)
	for _, s := range r.ticks {
		m = max(m, f(s))
	}
	return m
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-3*max(1, math.Abs(want)) {
		t.Errorf("%v: got %v, want %v", what, got, want)
	}
}

func count(t *testing.T, r result, name string, want int) {
	t.Helper()
	if got := len(r.named(name)); got != want {
		t.Errorf("%v: got %v hits, want %v", name, got, want)
	}
}

const three = "set_starting_verdant_dew(3);\n"

func TestPhantasmPerformance(t *testing.T) {
	r := run(t, "0", nascent, three+"nefer skill, charge:4;")
	for name, want := range map[string]float64{
		"Phantasm Performance (Nefer 1)": 0.4435, "Phantasm Performance (Nefer 2)": 0.5766,
		"Phantasm Performance (Shade 1)": 1.728, "Phantasm Performance (Shade 2)": 1.728,
		"Phantasm Performance (Shade 3)": 2.304,
	} {
		hits := r.named(name)
		if len(hits) != 3 {
			t.Fatalf("%v: got %v hits, want 3", name, len(hits))
		}
		near(t, name, hits[0].atk.Info.Mult, want)
		if lunar := hits[0].atk.Info.AttackTag == attacks.AttackTagDirectLunarBloom; lunar != strings.Contains(name, "Shade") {
			t.Errorf("%v: direct Lunar-Bloom is %v", name, lunar)
		}
	}
	// the fourth one is a regular Charged Attack: the dew and the charges are gone, and so is Shadow Dance
	count(t, r, "Charge Attack", 1)
	last := r.ticks[len(r.ticks)-1]
	if last.dance || last.phantasm != 0 || last.dew != 0 {
		t.Errorf("after three Phantasm Performances: %+v", last)
	}
	if used := 240 - minStam(r); math.Abs(used-50) > 1e-6 {
		t.Errorf("a Charged Attack outside Shadow Dance costs %v stamina, want 50", used)
	}
}

func minStam(r result) float64 {
	return -r.max(func(s state) float64 { return -s.stam })
}

func TestShadowDanceEndsOnExit(t *testing.T) {
	r := run(t, "0", nascent, three+"nefer skill; fischl attack; nefer charge;")
	count(t, r, "Phantasm Performance", 0)
	count(t, r, "Charge Attack", 1)
}

func TestShadowDanceCharge(t *testing.T) {
	r := run(t, "0", nascent, "nefer skill, charge;")
	count(t, r, "Charge Attack", 1)
	near(t, "stamina", 240-minStam(r), 25)
}

func TestEarlyCancel(t *testing.T) {
	r := run(t, "0", nascent, three+"nefer skill, charge[early_cancel=1], dash, charge, dash;")
	count(t, r, "Phantasm Performance (Nefer 1)", 2)
	count(t, r, "Phantasm Performance (Nefer 2)", 1)
	count(t, r, "Phantasm Performance (Shade 3)", 2)
}

func TestSlither(t *testing.T) {
	// no dew at all: 60 frames of Slither, then the regular hit
	r := run(t, "0", nascent, "nefer charge[hold=60], attack;")
	count(t, r, "Charge Attack", 1)
	near(t, "stamina", 240-minStam(r), 60*18.15/60+50)
	if d := r.named("Charge Attack")[0].frame - r.uses[0]; d != 20+60+24 {
		t.Errorf("hit after %v frames", d)
	}

	// dew appears during Slither: Phantasm Performance starts at once
	r = run(t, "0", nascent, "nahida skill; xingqiu skill; nefer skill, charge[hold=150];")
	count(t, r, "Phantasm Performance (Shade 3)", 1)
	count(t, r, "Charge Attack", 0)
	if d := r.named("Phantasm Performance (Nefer 1)")[0].frame - r.uses[0]; d <= 30 || d >= 180 {
		t.Errorf("Phantasm Performance hit %v frames after the charge started", d)
	}
}

// Slither provides dew on top of the regular generation, so waiting in it is faster than standing around.
func TestA4(t *testing.T) {
	first := func(script string) int {
		r := run(t, "0", nascent, "nahida skill; xingqiu skill; nefer skill"+script)
		for f, s := range r.ticks {
			if s.dew > 0 {
				return f
			}
		}
		t.Fatal("no dew")
		return 0
	}
	idle, slither := first("; wait(200);"), first(", charge[hold=150];")
	if slither >= idle {
		t.Errorf("first dew at %v idle, %v in Slither", idle, slither)
	}
}

const seeds = three + "lauma skill; xingqiu burst, attack; nefer attack:4, skill, attack:4, attack:4, charge;"

func TestSeedsAndVeil(t *testing.T) {
	r := run(t, "0", ascendant, seeds)
	veil := func(s state) float64 { return float64(s.veil) }
	if got := r.max(veil); got != 3 {
		t.Fatalf("veil: got %v, want 3", got)
	}
	hits := r.named("Phantasm Performance (Shade 3)")
	if len(hits) == 0 {
		t.Fatal("no Phantasm Performance")
	}
	near(t, "shade 3 with 3 stacks", hits[0].atk.Info.Mult, 2.304*1.24)
	base := r.ticks[r.uses[0]].em
	near(t, "elemental mastery", r.ticks[hits[0].frame-1].em-base, 100)

	// Seeds of Deceit never burst: no Lunar-Bloom core damage after the skill
	var skill int
	for _, h := range r.named("Senet") {
		skill = h.frame
	}
	for _, h := range r.hits {
		if h.frame > skill && h.atk.Info.AttackTag == attacks.AttackTagBloom {
			t.Errorf("a core burst on frame %v", h.frame)
		}
	}

	r = run(t, "0", nascent, strings.Replace(seeds, "lauma", nascent, 1))
	if got := r.max(veil); got != 0 {
		t.Errorf("veil without Ascendant Gleam: %v", got)
	}
}

func TestBurst(t *testing.T) {
	r := run(t, "0", nascent, "nefer burst;")
	for i, want := range [][]float64{{4.0435, 8.087}, {6.0653, 12.1306}} {
		hits := r.named("Sacred Vow")
		if len(hits) != 2 {
			t.Fatalf("got %v hits", len(hits))
		}
		near(t, "atk", hits[i].atk.Info.Mult, want[0])
		near(t, "em", hits[i].atk.Info.FlatDmg/r.ticks[0].em, want[1])
	}

	// C2: the skill gives 2 stacks, the burst spends them for 40% each
	r = run(t, "2", nascent, "nefer skill, burst;")
	hits := r.named("Sacred Vow")
	base := r.named("Senet")[0].atk.Snapshot.Stats[attributes.DmgP]
	near(t, "burst bonus", hits[1].atk.Snapshot.Stats[attributes.DmgP]-base, 2*0.4)
	if last := r.ticks[len(r.ticks)-1]; last.veil != 0 {
		t.Errorf("veil after the burst: %v", last.veil)
	}
}

func TestC1(t *testing.T) {
	r := run(t, "1", nascent, three+"nefer skill, charge;")
	near(t, "shade 1", r.named("Phantasm Performance (Shade 1)")[0].atk.Info.Mult, 1.728+0.6)
	near(t, "nefer 1", r.named("Phantasm Performance (Nefer 1)")[0].atk.Info.Mult, 0.4435)
}

func TestC2(t *testing.T) {
	r := run(t, "2", ascendant, three+"nefer skill, attack, skill, charge;")
	// 4 stacks: no Elemental Mastery yet
	near(t, "shade 1", r.named("Phantasm Performance (Shade 1)")[0].atk.Info.Mult, (1.728+0.6)*(1+4*0.08))
	near(t, "em", r.max(func(s state) float64 { return s.em }), r.ticks[0].em)

	r = run(t, "2", ascendant, "nefer skill, attack, skill, attack:4, attack:4, attack:4, attack:4, attack:3, skill;")
	if got := r.max(func(s state) float64 { return float64(s.veil) }); got != 5 {
		t.Fatalf("veil: got %v, want 5", got)
	}
	near(t, "em at 5 stacks", r.max(func(s state) float64 { return s.em }), r.ticks[0].em+200)
}

func TestC4(t *testing.T) {
	first := func(cons string) int {
		r := run(t, cons, nascent, "nahida skill; xingqiu skill; nefer skill; wait(200);")
		for f, s := range r.ticks {
			if s.dew > 0 {
				return f
			}
		}
		t.Fatal("no dew")
		return 0
	}
	if c2, c4 := first("2"), first("4"); c4 >= c2 {
		t.Errorf("first dew at %v on C2, %v on C4", c2, c4)
	}

	for cons, want := range map[string]bool{"2": false, "4": true} {
		r := run(t, cons, nascent, "nefer skill, attack;")
		got := false
		for _, st := range r.ticks {
			got = got || st.shred
		}
		if got != want {
			t.Errorf("C%v: Dendro RES lowered: %v", cons, got)
		}
	}
}

func TestC6(t *testing.T) {
	r := run(t, "6", ascendant, three+"nefer skill, charge, attack;")
	second := r.named("Phantasm Performance (Nefer 2)")[0].atk.Info
	if second.AttackTag != attacks.AttackTagDirectLunarBloom {
		t.Errorf("second hit: %+v", second)
	}
	near(t, "second hit", second.Mult, (0.85+0.6)*1.16)
	near(t, "elevation", second.Elevation, 0.15)
	near(t, "final hit", r.named("Phantasm Performance (Shade C6)")[0].atk.Info.Mult, (1.2+0.6)*1.16)
	count(t, r, "Phantasm Performance (Shade C6)", 1)
}
