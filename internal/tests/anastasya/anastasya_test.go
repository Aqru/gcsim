// Package anastasya checks her kit through whole sims: seals span characters, swaps and the script.
package anastasya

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
	anastasya = 0
	kaeya     = 1
)

// run plays script with Anastasya (first), Kaeya, Fischl and Raiden. tick, if set, is called every frame.
func run(t *testing.T, cons, script string, tick func(c *core.Core)) result {
	t.Helper()
	var sb strings.Builder
	for _, c := range []string{"anastasya", "kaeya", "fischl", "raiden"} {
		cn := "0"
		if c == "anastasya" {
			cn = cons
		}
		weapon := map[string]string{"kaeya": "dullblade", "raiden": "beginnersprotector"}[c]
		if weapon == "" {
			weapon = "huntersbow"
		}
		sb.WriteString(c + " char lvl=90/90 cons=" + cn + " talent=10,10,10;\n")
		sb.WriteString(c + " add weapon=\"" + weapon + "\" refine=1 lvl=1/20;\n")
		sb.WriteString(c + " add stats atk=1000 er=1;\n")
	}
	sb.WriteString("options iteration=1 duration=60 swap_delay=12;\n")
	sb.WriteString("target lvl=100 resist=0.1 radius=2 pos=0,2.4;\n")
	sb.WriteString("energy every interval=30,31 amount=10;\nactive anastasya;\n" + script)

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
		if atk.Info.ActorIndex == anastasya {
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

// Multipliers of talent level 10 from the 7.3 datamine
func TestMultipliers(t *testing.T) {
	love := run(t, "0", "anastasya skill, burst; kaeya attack; wait(1100); anastasya attack;", nil)
	honor := run(t, "0", `anastasya skill[hold=1], burst, attack:5;
anastasya skill[unseal=2], skill[unseal=3], skill[unseal=4];`, nil)
	for _, tc := range []struct {
		r    result
		abil string
		mult float64
		hits int // 0: at least one
	}{
		{love, "Polestar's Divine Judgment (Tap)", 2.1276, 1},
		{love, "Palestar Crown", 1.152, 0},
		{love, "To the New World", 3.6072, 1},
		{love, "Palestar Crown (Burst)", 0.2016, 0},
		{love, "Triumph", 4.008, 1},
		{honor, "Polestar's Divine Judgment (Hold)", 2.8368, 1},
		{honor, "The Evernight Yields to Dawn", 5.6112, 1},
		{honor, "Normal 0", 1.1286, 0},
		{honor, "Doom 1", 0.481, 6},
		{honor, "Doom 2", 2.004, 1},
		{honor, "Doom 3", 2.8056, 1},
	} {
		hits := tc.r.named(tc.abil)
		if len(hits) == 0 || (tc.hits > 0 && len(hits) != tc.hits) {
			t.Errorf("%v: %v hits, want %v", tc.abil, len(hits), tc.hits)
			continue
		}
		near(t, tc.abil, hits[0].atk.Info.Mult, tc.mult)
	}
	for _, h := range honor.named("Doom 1")[:5] {
		near(t, "Doom 1 must not ignore DEF", h.atk.Info.IgnoreDefPercent, 0)
	}
}

// She can't be swapped to until the meter is full (100 at 5 per second), then the swap uses Triumph.
func TestLoveSealAndTriumph(t *testing.T) {
	r := run(t, "0", "anastasya skill, burst; kaeya attack; anastasya attack;", nil)
	if len(r.swaps) != 2 {
		t.Fatalf("got swaps %v, want 2", r.swaps)
	}
	away := r.swaps[1].frame - r.swaps[0].frame
	// 2 points per stellar hit, at most 10 per 2s: from 10s (capped hits) to 20s (no hits)
	if away < 10*60 || away > 20*60 {
		t.Errorf("she came back after %v frames", away)
	}
	triumph := r.named("Triumph")
	if len(triumph) != 1 || triumph[0].frame != r.swaps[1].frame+28 {
		t.Errorf("got Triumph %v, want one 28 frames after the swap at %v", triumph, r.swaps[1].frame)
	}
}

// The Love session is over 20s after the burst: no more seal, and no Triumph 5s after that.
func TestLoveTriumphRunsOut(t *testing.T) {
	r := run(t, "0", "anastasya skill, burst; kaeya attack; wait(1600); anastasya attack;", nil)
	if n := len(r.named("Triumph")); n != 0 {
		t.Errorf("got %v Triumph hits after the grace period", n)
	}
}

func TestCrownTimerStandsStill(t *testing.T) {
	r := run(t, "0", "anastasya skill, burst; kaeya attack;", nil)
	crown := r.named("Palestar Crown")
	last := crown[len(crown)-1].frame
	if last < 38*60 || last > 42*60 {
		t.Errorf("last crown hit at frame %v, want about 40s", last)
	}
}

// A plain swap to a sealed character breaks the seal with Doom, a second one gets there.
func TestHonorSwapUsesDoom(t *testing.T) {
	r := run(t, "0", "anastasya skill[hold=1], burst, attack:5; kaeya attack;", nil)
	if len(r.named("Doom 1")) != 6 {
		t.Errorf("got %v Doom 1 hits, want 6", len(r.named("Doom 1")))
	}
	if len(r.swaps) != 1 || r.swaps[0].next != kaeya {
		t.Fatalf("got swaps %v, want one to Kaeya", r.swaps)
	}
	if doom := r.named("Doom 1")[0].frame; doom > r.swaps[0].frame {
		t.Errorf("Doom at %v is after the swap at %v", doom, r.swaps[0].frame)
	}
}

// Leaving the field ends the Blessing of Honor and lifts every seal.
func TestHonorEndsOffField(t *testing.T) {
	r := run(t, "0", "anastasya skill[hold=1], burst, attack:5; kaeya attack; anastasya attack; fischl attack;", nil)
	last := r.hits[len(r.hits)-1]
	if last.abil != "Normal 0" || last.atk.Info.Element.String() != "physical" {
		t.Errorf("her last hit is %v %v, want a bow shot", last.abil, last.atk.Info.Element)
	}
	for _, char := range r.c.Player.Chars() {
		if char.Sealed {
			t.Errorf("%v is still sealed", char.Base.Key)
		}
	}
}

// Without her attacks the honor meter is short of 120 at 14s: seals are lifted, Doom is gone.
func TestHonorSealTimesOut(t *testing.T) {
	sealed := 0
	r := run(t, "0", "anastasya skill[hold=1], burst; wait(900); kaeya attack;", func(c *core.Core) {
		if c.Player.ByIndex(kaeya).Sealed {
			sealed++
		}
	})
	if sealed < 14*60-2 || sealed > 14*60+2 {
		t.Errorf("sealed for %v frames, want 14s", sealed)
	}
	if n := len(r.named("Doom")); n != 0 {
		t.Errorf("got %v Doom hits", n)
	}
}

// C6 Love is one extra Triumph per skill, not one per swap.
func TestC6TriumphOnce(t *testing.T) {
	r := run(t, "6", "anastasya skill; kaeya attack; fischl attack; kaeya attack; fischl attack;", nil)
	hits := r.named("Triumph (C6)")
	if len(hits) != 1 {
		t.Fatalf("got %v C6 Triumphs, want 1", len(hits))
	}
	// C5 and C3 raise talents to 13: 8.016 is level 10 for the 200% hit
	if hits[0].atk.Info.Mult <= 8.016 {
		t.Errorf("got mult %v", hits[0].atk.Info.Mult)
	}
}
