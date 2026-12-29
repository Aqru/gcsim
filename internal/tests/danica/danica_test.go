// Package danica checks her kit through whole sims: her forms span swaps, the anchor and the burst.
package danica

import (
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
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

type swap struct{ frame, prev, next int }

type result struct {
	c     *core.Core
	hits  []hit
	swaps []swap
}

const (
	danica = 0
)

// run plays script with Danica (first), Kaeya, Fischl and Raiden. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"danica", "kaeya", "fischl", "raiden"} {
		cn := "0"
		if c == "danica" {
			cn = cons
		}
		weapon := map[string]string{"danica": "wastergreatsword", "kaeya": "dullblade", "raiden": "beginnersprotector"}[c]
		if weapon == "" {
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=60 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive danica;\n" + script)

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
		if atk.Info.ActorIndex == danica {
			r.hits = append(r.hits, hit{c.F, atk.Info.Abil, *atk})
		}
	}, "test-hits")
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		r.swaps = append(r.swaps, swap{c.F, args[0].(int), args[1].(int)})
	}, "test-swaps")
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

const (
	// enough Electro and Cryo hits off field for Will to Cleanse, and Stellar-Conduct
	toProtect = "danica skill; kaeya skill; fischl skill; wait(60); danica attack;"
	toPurge   = "kaeya skill; fischl skill; danica skill, attack:4, skill;"
)

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	guard := run(t, "0", toProtect, nil)
	clean := run(t, "0", "danica attack:4; "+toPurge, nil)
	burst := run(t, "0", "kaeya skill; fischl skill; danica skill, burst;", nil)
	for _, tc := range []struct {
		r    result
		abil string
		mult float64
		hits int // 0: at least one
	}{
		{clean, "Normal 0", 1.2552, 1},
		{clean, "Normal 2", 0.7488, 2},
		{clean, "Normal 3", 1.835, 1},
		{clean, "Scouring Anchor", 0.7695, 1},
		{clean, "Storm Anchor Normal 0", 1.3261, 1},
		{clean, "Storm Anchor Normal 1", 1.2131, 1},
		{clean, "Storm Anchor Normal 2", 0.7911, 2},
		{clean, "Storm Anchor Normal 3", 1.9386, 1},
		{clean, "Will to Purge", 1.4365, 1},
		{guard, "Storm Anchor (Coordinated)", 0.6854, 0},
		{guard, "Will to Protect", 1.2211, 1},
		{burst, "Burst", 1.3461, 0},
	} {
		hits := tc.r.named(tc.abil)
		if len(hits) == 0 || (tc.hits > 0 && len(hits) != tc.hits) {
			t.Errorf("%v: %v hits, want %v", tc.abil, len(hits), tc.hits)
			continue
		}
		near(t, tc.abil, hits[0].atk.Info.Mult, tc.mult)
	}
	ssc := burst.named("Burst (Stellar-Conduct)")
	if len(ssc) != 2 {
		t.Fatalf("got %v Stellar-Conduct burst hits, want 2", len(ssc))
	}
	near(t, "burst 1 SSC", ssc[0].atk.Info.Mult, 0.7959)
	near(t, "burst 5 SSC", ssc[1].atk.Info.Mult, 1.1933)
}

// Swapping in with a full Will to Cleanse uses Will to Protect, and not again for 16s.
func TestProtectOnSwap(t *testing.T) {
	r := run(t, "0", toProtect+"kaeya attack; wait(60); fischl attack:3; danica attack;", nil)
	if n := len(r.named("Will to Protect")); n != 1 {
		t.Errorf("got %v Will to Protect hits, want 1", n)
	}
	if n := len(r.named("Will to Purge")); n != 0 {
		t.Errorf("got %v Will to Purge hits in the Royal Guard form", n)
	}
}

// Will to Purge needs 100 Will to Cleanse: 25 per attack, then 50, 75, 100 with the passive.
// The anchor breaks after the fifth one.
func TestPurgeChain(t *testing.T) {
	r := run(t, "0", toPurge+"danica attack:2, skill, attack:2, skill, attack, skill, attack, skill; wait(120); danica attack;", nil)
	hits := r.named("Will to Purge")
	if len(hits) != 5 {
		t.Fatalf("got %v Will to Purge hits, want 5", len(hits))
	}
	if last := r.hits[len(r.hits)-1]; last.abil != "Normal 0" {
		t.Errorf("after the fifth one she hit with %v, want a plain attack", last.abil)
	}
}

// The Royal Guard form with the burst gives 10% of her ATK, at most 400; C1 doubles it.
func TestBurstBuffsTeam(t *testing.T) {
	for cons, want := range map[string]float64{"0": 1, "1": 2} {
		best, bare, none := 0.0, 0.0, 0.0
		script := toProtect + "danica burst; wait(200); fischl attack; wait(1500);"
		run(t, cons, script, func(c *core.Core) {
			atk := c.Player.ByIndex(2).TotalAtk()
			if c.F == 1 {
				bare = atk
			}
			best = max(best, atk)
			none = c.Player.ByIndex(0).TotalAtk()
		})
		// her own ATK while in the form has 20% more ATK% from the passive
		d := (best - bare) / want
		if d < 0.1*none || d > 0.125*none {
			t.Errorf("C%v: +%v ATK with her ATK at %v", cons, d, none)
		}
	}
	// without the form the burst gives nobody ATK
	bare, best := 0.0, 0.0
	run(t, "0", "kaeya skill; fischl skill; danica burst; wait(300);", func(c *core.Core) {
		atk := c.Player.ByIndex(2).TotalAtk()
		if c.F == 1 {
			bare = atk
		}
		best = max(best, atk)
	})
	near(t, "ATK without the form", best, bare)
}

func TestBurstFillsWillInCleanerForm(t *testing.T) {
	r := run(t, "0", toPurge+"danica burst, skill;", nil)
	hits := r.named("Will to Purge")
	if len(hits) != 2 {
		t.Fatalf("got %v Will to Purge hits, want 2", len(hits))
	}
	near(t, "enhanced Will to Purge", hits[1].atk.Info.Mult, 1.4365*1.7027)
}

func TestC2(t *testing.T) {
	r := run(t, "2", "kaeya skill; fischl skill; danica attack[hold=1];", nil)
	protect, purge := r.named("Will to Protect"), r.named("Will to Purge")
	if len(protect) != 1 || len(purge) != 1 {
		t.Fatalf("got %v Protect and %v Purge, want 1 and 1", len(protect), len(purge))
	}
	near(t, "Will to Purge with the edict", purge[0].atk.Info.Mult, 1.4365*1.5)
	if a, b := purge[0].atk.Info.FlatDmg, protect[0].atk.Info.FlatDmg; b == 0 || a < 4*b {
		t.Errorf("flat DMG %v and %v, want 500%% and 80%% of ATK", a, b)
	}
}
