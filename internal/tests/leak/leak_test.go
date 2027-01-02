// Package leak checks that a finished run leaves no goroutines behind.
package leak

import (
	"context"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
	"github.com/genshinsim/gcsim/pkg/stats"
)

// the script fails after the sim has started: the run returns while the workers are still busy
const failing = `
options iteration=20 duration=20 swap_delay=12 workers=4;
target lvl=100 resist=0.1 radius=1 pos=0,1;
xiangling char lvl=90/90 cons=0 talent=9,9,9;
xiangling add weapon="whitetassel" refine=1 lvl=90/90;
active xiangling;
xiangling attack;
no_such_function();
`

func TestFailedRunLeavesNoGoroutines(t *testing.T) {
	file := ast.NewFile()
	cfg, gcsl, err := simulator.Parse(file, failing)
	if err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func() error{
		"simulator": func() error {
			_, err := simulator.RunWithConfig(context.Background(), file, failing, cfg, gcsl, simulator.Options{}, time.Now())
			return err
		},
		"optstats": func() error {
			_, err := optstats.RunWithConfigCustomStats(context.Background(), failing, file, cfg, gcsl, simulator.Options{}, 1,
				optstats.OptimizerERStat, func(optstats.CustomEnergyStatsBuffer) {})
			return err
		},
	} {
		before := runtime.NumGoroutine()
		for range 20 {
			if run() == nil {
				t.Fatal("the script must fail")
			}
		}
		// workers finish the sim they are in after the run has returned
		for range 100 {
			if runtime.NumGoroutine() <= before {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if left := runtime.NumGoroutine() - before; left > 0 {
			t.Errorf("%v: %v goroutines left after 20 failed runs", name, left)
		}
	}
}

// frames counts the frames of all sims in this process, as a collector with a shared total does.
var frames atomic.Int64

type frameCounter struct{}

func (frameCounter) Flush(*core.Core, *stats.Result) {}

func init() {
	stats.Register(stats.Config{Name: "leak-test-frames", New: func(c *core.Core) (stats.Collector, error) {
		c.Events.Subscribe(event.OnTick, func(...any) { frames.Add(1) }, "leak-test-frames")
		return frameCounter{}, nil
	}})
}

func TestFailedRunIsOverWhenItReturns(t *testing.T) {
	// some iterations fail at once, the others play on
	script := strings.Replace(failing, "no_such_function();", "if rand() < 0.3 { no_such_function(); } while 1 { xiangling attack; }", 1)
	script = strings.Replace(script, "duration=20", "duration=600", 1)
	file := ast.NewFile()
	cfg, gcsl, err := simulator.Parse(file, script)
	if err != nil {
		t.Fatal(err)
	}
	late := 0
	for range 20 {
		if _, err := simulator.RunWithConfig(context.Background(), file, script, cfg, gcsl, simulator.Options{}, time.Now()); err == nil {
			continue
		}
		before := frames.Load()
		time.Sleep(5 * time.Millisecond)
		if frames.Load() != before {
			late++
		}
	}
	if late > 0 {
		t.Errorf("%v of 20 failed runs still played after they had returned", late)
	}
}
