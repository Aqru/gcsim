package simulator

// genshin-lab patch 0003: the decision trace only reads state, so DPS stays the same with it on.

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

const traceCfg = `
xiangling char lvl=90/90 cons=6 talent=9,9,9;
xiangling add weapon="thecatch" refine=5 lvl=90/90;
xiangling add set="emblemofseveredfate" count=4;
xiangling add stats hp=4780 atk=311 er=0.518 pyro%=0.466 cr=0.311;
bennett char lvl=90/90 cons=6 talent=9,9,9;
bennett add weapon="favoniussword" refine=5 lvl=90/90;
bennett add set="noblesseoblige" count=4;
bennett add stats hp=4780 atk=311 er=0.518 pyro%=0.466 cr=0.311;
xingqiu char lvl=90/90 cons=6 talent=9,9,9;
xingqiu add weapon="sacrificialsword" refine=5 lvl=90/90;
xingqiu add set="emblemofseveredfate" count=4;
xingqiu add stats hp=4780 atk=311 er=0.518 hydro%=0.466 cr=0.311;
sucrose char lvl=90/90 cons=6 talent=9,9,9;
sucrose add weapon="sacrificialfragments" refine=5 lvl=90/90;
sucrose add set="viridescentvenerer" count=4;
sucrose add stats hp=4780 atk=311 er=0.518 em=187 em=187;
options iteration=1 duration=40 swap_delay=12;
target lvl=100 resist=0.1 radius=2 pos=0,2.4 hp=999999999;
energy every interval=480,720 amount=1;
active xiangling;
fn opener() { bennett burst; }
while 1 {
  opener();
  xingqiu burst, skill;
  if .xiangling.burst.ready { xiangling burst; }
  xiangling skill;
  sucrose skill, attack:2;
  bennett skill;
}
`

func traceRun(t *testing.T) float64 {
	t.Helper()
	file := ast.NewFile()
	cfg, gcsl, err := Parse(file, traceCfg)
	if err != nil {
		t.Fatal(err)
	}
	res, err := RunWithSeededConfig(context.Background(), file, traceCfg, cfg, gcsl, []int64{42})
	if err != nil {
		t.Fatal(err)
	}
	return *res.Statistics.DPS.Mean
}

func TestDecisionTraceKeepsDPS(t *testing.T) {
	off := traceRun(t)
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	t.Setenv("GCSIM_DECISION_TRACE", path)
	t.Setenv("GCSIM_DECISION_TRACE_FIELDS", "xiangling.burst.ready,bennett.energy")
	t.Setenv("GCSIM_DECISION_TRACE_CHAR_FIELDS", "dash.ready,nosuchfield,nightsoul.points")
	on := traceRun(t)
	if off != on {
		t.Fatalf("trace changed DPS: %v without, %v with", off, on)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	type rec struct {
		Seq    int                   `json:"seq"`
		ExecF  *int                  `json:"exec_f"`
		Action string                `json:"action"`
		Loops  []struct{ Iter int }  `json:"loops"`
		Calls  []struct{ Fn string } `json:"calls"`
		Reads  []struct{ F string }  `json:"reads"`
		Watch  map[string]float64    `json:"watch"`
		Chars  []struct {
			Key string
			X   map[string]float64
		} `json:"chars"`
	}
	n, maxIter, reads, calls := 0, 0, 0, 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var r rec
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		if r.Seq != n || len(r.Chars) != 4 || len(r.Loops) != 1 {
			t.Fatalf("bad line %d: %s", n, sc.Text())
		}
		if _, ok := r.Watch[".bennett.energy"]; !ok {
			t.Fatalf("watch field missing: %s", sc.Text())
		}
		if _, ok := r.Chars[0].X["dash.ready"]; !ok || len(r.Chars[0].X) != 1 {
			t.Fatalf("char fields: want only dash.ready, got %v", r.Chars[0].X)
		}
		maxIter = max(maxIter, r.Loops[0].Iter)
		for _, x := range r.Reads {
			if x.F == ".xiangling.burst.ready" {
				reads++
			}
		}
		if len(r.Calls) == 1 && r.Calls[0].Fn == "opener" {
			calls++
		}
		n++
	}
	if n < 20 || maxIter < 2 || reads < 2 || calls < 2 {
		t.Fatalf("trace too thin: %d decisions, loop iter %d, %d reads, %d calls in opener", n, maxIter, reads, calls)
	}
}
