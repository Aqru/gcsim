// Package gear checks weapon and artifact set fixes through whole sims, one file per item.
package gear

import (
	"fmt"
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

// member is one character of the test team; empty weapon params, set and stats are left out.
type member struct {
	name   string
	cons   int
	weapon string
	refine int
	params string // of the weapon, "stacks=1"
	set    string
	count  int
	stats  string // "em=100 er=1"
}

type run struct {
	c    *core.Core
	hits []info.AttackEvent
}

type opts struct {
	enemies int              // 1 when zero
	spread  float64          // metres between enemies
	seconds int              // 30 when zero
	extra   string           // more config lines, "hurt every ..."
	setup   func(*core.Core) // before the first frame: subscribe to events here
	tick    func(*core.Core) // every frame
}

// play runs the script once with a fixed seed; the first member starts on field.
func play(t *testing.T, team []member, script string, o opts) run {
	t.Helper()
	var sb strings.Builder
	for _, m := range team {
		fmt.Fprintf(&sb, "%v char lvl=90/90 cons=%v talent=10,10,10;\n", m.name, m.cons)
		params := ""
		if m.params != "" {
			params = "+params=[" + m.params + "]"
		}
		fmt.Fprintf(&sb, "%v add weapon=\"%v\" refine=%v lvl=90/90 %v;\n", m.name, m.weapon, max(m.refine, 1), params)
		if m.set != "" {
			fmt.Fprintf(&sb, "%v add set=\"%v\" count=%v;\n", m.name, m.set, max(m.count, 2))
		}
		if m.stats != "" {
			fmt.Fprintf(&sb, "%v add stats %v;\n", m.name, m.stats)
		}
	}
	if o.seconds == 0 {
		o.seconds = 30
	}
	fmt.Fprintf(&sb, "options iteration=1 duration=%v swap_delay=12;\n", o.seconds)
	for i := range max(o.enemies, 1) {
		fmt.Fprintf(&sb, "target lvl=100 resist=0.1 radius=1 pos=%v,2;\n", float64(i)*o.spread)
	}
	fmt.Fprintf(&sb, "energy every interval=30,31 amount=10;\n%v\nactive %v;\n%v", o.extra, team[0].name, script)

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
	r := run{c: c}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		r.hits = append(r.hits, *args[1].(*info.AttackEvent))
	}, "test-hits")
	if o.setup != nil {
		o.setup(c)
	}
	if o.tick != nil {
		c.Events.Subscribe(event.OnTick, func(...any) { o.tick(c) }, "test-tick")
	}
	s, err := simulation.New(cfg, ev, c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return r
}

// named keeps the hits whose ability name starts with prefix.
func (r run) named(prefix string) []info.AttackEvent {
	var out []info.AttackEvent
	for _, h := range r.hits {
		if strings.HasPrefix(h.Info.Abil, prefix) {
			out = append(out, h)
		}
	}
	return out
}

func TestHelperPlays(t *testing.T) {
	r := play(t, []member{{name: "ganyu", weapon: "huntersbow", set: "blizzardstrayer", count: 4, stats: "em=100"}}, "ganyu attack:3;", opts{})
	if len(r.named("Normal")) != 3 {
		t.Errorf("hits: %v, want 3 normals", len(r.hits))
	}
}
