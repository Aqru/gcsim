// Package vesna checks her kit through whole sims: Sword Essence, levels of Windborne Sword, pinions
// and Stellar-Swirl blades.
package vesna

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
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
	abil  string
	atk   info.AttackEvent
}

type result struct {
	c    *core.Core
	hits []hit
}

const vesna = 0

// run plays script with Vesna (first), Kaeya, Fischl and Barbara. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"vesna", "kaeya", "fischl", "barbara"} {
		cn := "0"
		if c == "vesna" {
			cn = cons
		}
		weapon := map[string]string{"vesna": "dullblade", "kaeya": "dullblade", "barbara": "apprenticesnotes"}[c]
		if weapon == "" {
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 em=200 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=30 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive vesna;\n" + script)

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
		if atk.Info.ActorIndex == vesna {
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

// cond reads Vesna's conditions every frame
func cond(t *testing.T, c *core.Core, field string) int {
	t.Helper()
	v, err := c.Player.ByIndex(vesna).Condition([]string{field})
	if err != nil {
		t.Fatal(err)
	}
	return v.(int)
}

// at is the value of field on frame f
func at(t *testing.T, cons, script, field string, f int) int {
	t.Helper()
	got := -1
	run(t, cons, script, func(c *core.Core) {
		if c.F == f {
			got = cond(t, c, field)
		}
	})
	return got
}

const swirl = "kaeya skill; " // a Cryo aura, then Stellar-Swirl from her hits

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	r := run(t, "0", "vesna attack:6, attack, charge, skill; wait(120); vesna attack, skill, skill; wait(60); vesna burst; wait(20); vesna skill; wait(300);", nil)
	for abil, mult := range map[string]float64{
		"Normal 0": 0.799, "Normal 1": 0.9622, "Normal 2": 0.5551, "Normal 3": 1.1696, "Normal 4": 1.2342, "Normal 5": 1.428,
		"Charge Attack": 2.6299, "The Art of Victory": 0.72,
		"Windborne Sword Lv. 1": 0.72, "Windborne Sword Lv. 2": 1.08, "Wind Pinion": 0.1872,
		// 10% per stack of Disciplinary Action: the sword or burst itself is counted
		"Windborne Sword Lv. 2 Spirit Blade":           2.016 * 1.2,
		"For the Tsaritsa! Spirit Blade":               4.7376 * 1.3,
		"Windborne Sword Lv. 3 Spirit Blade":           0.8064 * 1.4,
		"Windborne Sword Lv. 3 Spirit Blade Final Hit": 2.8224 * 1.4,
	} {
		n := 0
		for _, h := range r.hits {
			if h.abil == abil {
				near(t, abil, h.atk.Info.Mult, mult)
				n++
			}
		}
		if n == 0 {
			t.Errorf("no %q", abil)
		}
	}
	if n := len(r.named("Windborne Sword Lv. 3 Spirit Blade")); n != 5 {
		t.Errorf("Lv. 3: got %v blades, want 4 and the final one", n)
	}
}

// 6 pinions are a stack. N3, N6 and the Charged Attack summon two, other attacks one.
func TestEssence(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   int
	}{
		{"vesna attack:6, attack, charge; wait(300);", 0}, // not in the mode
		{"vesna skill; wait(300);", 12},
		{"vesna skill, skill; wait(300);", 6},
		{"vesna skill, skill, skill, attack; wait(300);", 1},
		{"vesna skill, skill, skill, attack:3; wait(300);", 4},
		{"vesna skill, skill, skill, attack:6; wait(300);", 8},
		{"vesna skill, skill, skill, attack:1, charge; wait(300);", 3},
		{"vesna skill, attack:6; wait(300);", 18},                  // 3 stacks at most
		{"vesna burst; wait(20); vesna skill; wait(300);", 18},     // the stack of the burst stays for the next mode
		{"vesna skill, skill, burst; wait(300);", 12},              // and is added in the mode
		{"vesna skill; kaeya attack; vesna attack; wait(300);", 0}, // leaving the field ends it all
	} {
		if got := at(t, "0", tc.script, "sword-essence-parts", 599); got != tc.want {
			t.Errorf("%v got %v, want %v", tc.script, got, tc.want)
		}
	}

	r := run(t, "0", "vesna skill, attack:6, attack, charge; wait(100);", nil)
	if n := len(r.named("Wind Pinion")); n != 11 {
		t.Errorf("got %v pinions, want 1+1+2+1+1+2, 1 and 2", n)
	}
	if n := len(run(t, "0", "vesna attack:6, attack, charge; wait(100);", nil).named("Wind Pinion")); n != 0 {
		t.Errorf("got %v pinions out of the mode", n)
	}
}

const rotation = "vesna skill, attack, charge, skill, attack, charge, skill, burst, skill, attack, charge, skill, attack, charge, skill; "

// The usual rotation: the third sword at the highest level ends the mode, its last blade is in it
func TestModeEnds(t *testing.T) {
	last, end := 0, 0
	prev := 0
	r := run(t, "0", rotation+"vesna attack; wait(200);", func(c *core.Core) {
		lvl := cond(t, c, "sword-level")
		if prev != 0 && lvl == 0 {
			end = c.F
		}
		prev = lvl
	})
	blades := r.named("Windborne Sword Lv. 3 Spirit Blade Final Hit")
	if len(blades) != 3 {
		t.Fatalf("got %v swords at Lv. 3, want 3", len(blades))
	}
	last = blades[2].frame
	if end <= last || end > last+3 {
		t.Errorf("the mode ended on %v, the last blade was on %v", end, last)
	}
	// 5 swords and a burst
	near(t, "last blade", blades[2].atk.Info.Mult, 2.8224*1.6)

	// without them it lasts 15s
	r = run(t, "0", "vesna skill; wait(850); vesna attack; wait(200); vesna attack; wait(50);", nil)
	if n := len(r.named("Wind Pinion")); n != 1 {
		t.Errorf("got %v pinions, want only the one within 15s", n)
	}
}

// Pinions, swords and blades share an ICD: every other hit applies Anemo, resets after 2s
func TestICD(t *testing.T) {
	r := run(t, "0", "vesna skill, skill, skill; wait(100);", nil)
	hits := r.named("Windborne")
	if len(hits) != 3 {
		t.Fatalf("got %v hits, want Lv. 1, Lv. 2 and its blade", len(hits))
	}
	for _, h := range hits {
		if h.atk.Info.ICDTag != attacks.ICDTagElementalArt || h.atk.Info.ICDGroup != attacks.ICDGroupVesnaSkill {
			t.Errorf("%v: tag %v, group %v", h.abil, h.atk.Info.ICDTag, h.atk.Info.ICDGroup)
		}
	}
	if got := attacks.ICDGroupEleApplicationSequence[attacks.ICDGroupVesnaSkill]; len(got) != 2 || got[0] != 1 || got[1] != 0 {
		t.Errorf("sequence %v", got)
	}
	if got := attacks.ICDGroupResetTimer[attacks.ICDGroupVesnaSkill]; got != 120 {
		t.Errorf("reset after %v", got)
	}
}

// With the radiance blades and the burst are Stellar-Swirl DMG, swords and pinions are not
func TestStellarSwirl(t *testing.T) {
	r := run(t, "0", swirl+"vesna skill, skill, burst, skill, attack; wait(200);", nil)
	for _, h := range r.hits {
		blade := strings.Contains(h.abil, "Spirit Blade")
		if direct := h.atk.Info.AttackTag == attacks.AttackTagDirectStellarSwirl; direct != blade {
			t.Errorf("%v on %v: tag %v", h.abil, h.frame, h.atk.Info.AttackTag)
		}
		if blade {
			near(t, h.abil+" ignored DEF", h.atk.Info.IgnoreDefPercent, 1)
			if h.atk.Info.BaseDmgBonus <= 0 || h.atk.Info.BaseDmgBonus > 0.14 {
				t.Errorf("%v: base DMG bonus %v", h.abil, h.atk.Info.BaseDmgBonus)
			}
		}
	}
	if len(r.named("Windborne Sword Lv. 2 Spirit Blade")) == 0 {
		t.Error("no blades")
	}
}

// Truth Prevails with 2 Cryo and Anemo and 2 others, only with the radiance; C4 makes it 3 times that
func TestA4(t *testing.T) {
	for cons, k := range map[string]float64{"0": 1, "4": 3} {
		var atk, em [2]float64
		script := "kaeya skill; vesna skill; wait(300);"
		run(t, cons, script, func(c *core.Core) {
			ch := c.Player.ByIndex(vesna)
			i := 0
			if ch.StatusIsActive("radiance-stellar-swirl") {
				i = 1
			}
			atk[i], em[i] = ch.Stat(attributes.ATKP), ch.Stat(attributes.EM)
		})
		if atk[1] == 0 {
			t.Fatal("no radiance")
		}
		want := 0.12 * k
		if cons == "4" {
			want += 0.4 // C2, she gets max stacks with the skill
		}
		near(t, "C"+cons+" ATK%", atk[1]-atk[0], want)
		near(t, "C"+cons+" EM", em[1]-em[0], 50*k)
	}
}

// C1: 4 swords at the highest level, the first of them for free, 20% more Stellar-Swirl DMG in the mode
func TestC1(t *testing.T) {
	r := run(t, "1", "vesna skill, skill, skill, skill; wait(100);", nil)
	if n := len(r.named("Windborne Sword Lv. 3 Spirit Blade Final Hit")); n != 1 {
		t.Errorf("got %v swords at Lv. 3 without essence, want 1", n)
	}
	r = run(t, "1", rotation+"vesna skill; wait(100);", nil)
	if n := len(r.named("Windborne Sword Lv. 3 Spirit Blade Final Hit")); n != 4 {
		t.Errorf("got %v swords at Lv. 3, want 4", n)
	}
	if got := at(t, "1", "vesna skill, skill, skill, skill; wait(300);", "sword-essence-parts", 500); got != 0 {
		t.Errorf("got %v essence", got)
	}
}

func TestC2(t *testing.T) {
	var atk [7]float64
	run(t, "2", "vesna attack, skill; kaeya attack:4; wait(60);", func(c *core.Core) {
		ch := c.Player.ByIndex(vesna)
		atk[cond(t, c, "disciplinary-action")] = ch.Stat(attributes.ATKP)
	})
	near(t, "ATK with max stacks", atk[6]-atk[0], 0.4)
}

// Transpose is on either button within 5s of a sword at the highest level
func TestC6(t *testing.T) {
	for _, button := range []string{"skill", "attack"} {
		// C1 lets the third sword be for free
		r := run(t, "6", "vesna skill, skill, skill, skill, "+button+"; wait(100);", nil)
		sword, blade := r.named("Windborne Sword: Transpose (C6)"), r.named("Windborne Sword: Transpose Spirit Blade")
		if len(sword) != 1 || len(blade) != 1 {
			t.Fatalf("%v: got %v swords and %v blades", button, len(sword), len(blade))
		}
		near(t, "sword", sword[0].atk.Info.Mult, 1.5)
		near(t, "blade", blade[0].atk.Info.Mult, 2*1.6)
		if n := len(r.named("Wind Pinion")); n != 3 {
			t.Errorf("%v: got %v pinions", button, n)
		}
	}
	if n := len(run(t, "6", "vesna skill, skill, skill, skill; wait(400); vesna attack; wait(100);", nil).named("Windborne Sword: Transpose")); n != 0 {
		t.Error("Transpose after 5s")
	}
	if n := len(run(t, "6", "vesna skill, skill, skill, skill; kaeya attack; vesna attack; wait(100);", nil).named("Windborne Sword: Transpose")); n != 0 {
		t.Error("Transpose after leaving the field")
	}
}
