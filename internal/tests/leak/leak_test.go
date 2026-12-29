// Package leak checks that a finished run leaves no goroutines behind (0019-goroutine-leak.patch).
package leak

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/optimization/optstats"
	"github.com/genshinsim/gcsim/pkg/simulator"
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
