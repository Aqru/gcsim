// Package attackpool checks that sims which reuse the attack events of an earlier sim are not
// affected by how that sim ended.
package attackpool

import (
	"context"
	"reflect"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/model"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

const team = `
options iteration=4 duration=30 swap_delay=12 workers=1;
target lvl=100 resist=0.1 radius=1 pos=0,1;
xiangling char lvl=90/90 cons=4 talent=9,9,9;
xiangling add weapon="whitetassel" refine=1 lvl=90/90;
fischl char lvl=90/90 cons=6 talent=9,9,9;
fischl add weapon="rust" refine=1 lvl=90/90;
active fischl;
`

const rotation = `
fischl skill;
xiangling skill, burst;
`

func run(ctx context.Context, t *testing.T, script string) (*model.SimulationStatistics, error) {
	t.Helper()
	file := ast.NewFile()
	cfg, gcsl, err := simulator.Parse(file, script)
	if err != nil {
		t.Fatal(err)
	}
	res, err := simulator.RunWithSeededConfig(ctx, file, script, cfg, gcsl, []int64{1, 2, 3, 4})
	if err != nil {
		return nil, err
	}
	return res.Statistics, nil
}

func TestSimAfterInterruptedSim(t *testing.T) {
	normal := team + rotation + "while 1 { xiangling attack:3; }"
	want, err := run(context.Background(), t, normal)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for name, interrupt := range map[string]func() error{
		// Oz, Guoba and Pyronado still have hits queued
		"script error": func() error {
			_, err := run(context.Background(), t, team+rotation+"xiangling attack:3; no_such_function();")
			return err
		},
		// the run returns while its workers are still inside a sim
		"cancelled": func() error {
			_, err := run(cancelled, t, normal)
			return err
		},
	} {
		for range 10 {
			if interrupt() == nil {
				t.Fatalf("%v: the run must fail", name)
			}
			got, err := run(context.Background(), t, normal)
			if err != nil {
				t.Fatalf("after %v: %v", name, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("after %v the same sim gives another answer", name)
			}
		}
	}
}
