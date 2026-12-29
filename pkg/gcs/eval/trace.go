package eval

// Decision trace (genshin-lab patch 0003). Off unless GCSIM_DECISION_TRACE names a file: then the
// first evaluator of the process writes one JSON line per action the program hands to the sim,
// with the state the program saw when it chose it. Only reads state, so DPS stays the same.
// Meant for one iteration with one worker (`options iteration=1`).

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/genshinsim/gcsim/pkg/conditional"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
)

var traceClaim sync.Once

// newTracer returns the tracer for the first evaluator of the process when the trace is on
func newTracer(e *Eval) *tracer {
	path := os.Getenv("GCSIM_DECISION_TRACE")
	if path == "" || e.Core == nil {
		return nil
	}
	var t *tracer
	traceClaim.Do(func() {
		f, err := os.Create(path)
		if err != nil {
			return
		}
		t = &tracer{e: e, file: f, w: bufio.NewWriter(f)}
		t.watch = traceFieldList(os.Getenv("GCSIM_DECISION_TRACE_FIELDS"))
		t.charFields = traceFieldList(os.Getenv("GCSIM_DECISION_TRACE_CHAR_FIELDS"))
	})
	return t
}

func traceFieldList(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimPrefix(strings.TrimSpace(s), "."); s != "" {
			out = append(out, s)
		}
	}
	return out
}

type tracer struct {
	// fields asked of every character (.<char>.<field>), kept where the character answers
	charFields []string
	mu         sync.Mutex
	e          *Eval
	file       *os.File
	w          *bufio.Writer
	watch      []string
	seq        int
	loops      []*traceLoop
	calls      []traceCall
	reads      []traceRead
	seen       map[string]bool
	pending    *traceRec
	swapF      int
	closed     bool
}

type traceLoop struct {
	Line int    `json:"line"`
	Kind string `json:"kind"`
	Iter int    `json:"iter"`
}

type traceCall struct {
	Line int    `json:"line"`
	Fn   string `json:"fn"`
}

type traceRead struct {
	F string  `json:"f"`
	V float64 `json:"v"`
}

type traceAbil struct {
	Ready   bool `json:"ready"`
	CD      int  `json:"cd"`
	Charges int  `json:"charges"`
}

type traceChar struct {
	Key       string             `json:"key"`
	Energy    float64            `json:"energy"`
	EnergyMax float64            `json:"energymax"`
	HPRatio   float64            `json:"hpratio"`
	Normal    int                `json:"normal"`
	Skill     traceAbil          `json:"skill"`
	Burst     traceAbil          `json:"burst"`
	Mods      map[string]int     `json:"mods"`
	Perm      []string           `json:"perm"`
	Tags      map[string]int     `json:"tags,omitempty"`
	X         map[string]float64 `json:"x,omitempty"`
}

type traceRec struct {
	Seq      int                `json:"seq"`
	F        int                `json:"f"`
	ExecF    *int               `json:"exec_f"`
	Active   string             `json:"active"`
	Char     string             `json:"char"`
	Action   string             `json:"action"`
	Param    map[string]int     `json:"param,omitempty"`
	Implicit bool               `json:"implicit_swap,omitempty"`
	Line     int                `json:"line"`
	Col      int                `json:"col"`
	Loops    []traceLoop        `json:"loops"`
	Calls    []traceCall        `json:"calls,omitempty"`
	SinceSw  int                `json:"since_swap"`
	SwapCD   int                `json:"swap_cd"`
	Prev     string             `json:"prev_action"`
	Reads    []traceRead        `json:"reads"`
	Watch    map[string]float64 `json:"watch,omitempty"`
	Status   map[string]int     `json:"status,omitempty"`
	Enemy    map[string]float64 `json:"enemy,omitempty"`
	Chars    []traceChar        `json:"chars"`
}

// safeEval is conditional.Eval that turns a panic (a bad field) into an error: the trace must not stop the sim
func safeEval(c *core.Core, fields []string) (v any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return conditional.Eval(c, fields)
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func (t *tracer) read(n *ast.Field, o Obj) {
	key := "." + strings.Join(n.Value, ".")
	if t.seen == nil {
		t.seen = make(map[string]bool)
	}
	if t.seen[key] {
		return
	}
	t.seen[key] = true
	v := 0.0
	if num, ok := o.(*number); ok {
		v = ntof(num)
	}
	t.reads = append(t.reads, traceRead{F: key, V: v})
}

func (t *tracer) pushLoop(pos ast.Pos, kind string) *traceLoop {
	l := &traceLoop{Line: t.e.file.Position(pos).Line, Kind: kind, Iter: -1}
	t.loops = append(t.loops, l)
	return l
}

func (t *tracer) popLoop() { t.loops = t.loops[:len(t.loops)-1] }

func (t *tracer) pushCall(pos ast.Pos, fn string) {
	t.calls = append(t.calls, traceCall{Line: t.e.file.Position(pos).Line, Fn: fn})
}

func (t *tracer) popCall() { t.calls = t.calls[:len(t.calls)-1] }

// decide records the action w the program hands to the sim from the call at pos
func (t *tracer) decide(pos ast.Pos, w *action.Eval, implicit bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.flush()
	c := t.e.Core
	p := t.e.file.Position(pos)
	r := &traceRec{
		Seq: t.seq, F: c.F, Active: c.Player.ActiveChar().Base.Key.String(),
		Action: w.Action.String(), Param: w.Param, Implicit: implicit,
		Line: p.Line, Col: p.Column, SinceSw: c.F - t.swapF, SwapCD: c.Player.SwapCD,
		Prev: c.Player.LastAction.Type.String(), Reads: t.reads,
		Loops: make([]traceLoop, 0, len(t.loops)),
	}
	if w.Char != keys.NoChar {
		r.Char = w.Char.String()
	}
	if w.Action == action.ActionWait || w.Action == action.ActionDelay {
		f := c.F
		r.ExecF = &f
	}
	for _, l := range t.loops {
		r.Loops = append(r.Loops, *l)
	}
	r.Calls = append(r.Calls, t.calls...)
	if r.Reads == nil {
		r.Reads = []traceRead{}
	}
	t.seq++
	t.reads = nil
	t.seen = nil
	if len(t.watch) > 0 {
		r.Watch = make(map[string]float64, len(t.watch))
		for _, f := range t.watch {
			if v, err := safeEval(c, strings.Split(f, ".")); err == nil {
				if x, ok := toFloat(v); ok {
					r.Watch["."+f] = x
				}
			}
		}
	}
	c.Status.EachActive(func(k string, d int) {
		if r.Status == nil {
			r.Status = make(map[string]int)
		}
		r.Status[k] = d
	})
	for _, el := range []string{"pyro", "hydro", "electro", "cryo", "dendro", "quicken", "frozen", "geo", "burning"} {
		if v, err := safeEval(c, []string{"element", "t0", el}); err == nil {
			if x, ok := toFloat(v); ok && x > 0 {
				if r.Enemy == nil {
					r.Enemy = make(map[string]float64)
				}
				r.Enemy[el] = x
			}
		}
	}
	for _, ch := range c.Player.Chars() {
		tc := traceChar{
			Key: ch.Base.Key.String(), Energy: ch.Energy, EnergyMax: ch.EnergyMax,
			HPRatio: ch.CurrentHPRatio(), Normal: ch.NextNormalCounter(), Mods: map[string]int{},
		}
		for i, a := range []action.Action{action.ActionSkill, action.ActionBurst} {
			ok, _ := ch.ActionReady(a, nil)
			ab := traceAbil{Ready: ok, CD: ch.Cooldown(a), Charges: ch.Charges(a)}
			if i == 0 {
				tc.Skill = ab
			} else {
				tc.Burst = ab
			}
		}
		tc.Perm = []string{}
		ch.EachActiveMod(func(k string, d int) {
			if d < 0 {
				tc.Perm = append(tc.Perm, k)
			} else {
				tc.Mods[k] = d
			}
		})
		sort.Strings(tc.Perm)
		for _, f := range t.charFields {
			if v, err := safeEval(c, append([]string{tc.Key}, strings.Split(f, ".")...)); err == nil {
				if x, ok := toFloat(v); ok {
					if tc.X == nil {
						tc.X = make(map[string]float64)
					}
					tc.X[f] = x
				}
			}
		}
		for k, v := range ch.Tags {
			if v != 0 {
				if tc.Tags == nil {
					tc.Tags = make(map[string]int)
				}
				tc.Tags[k] = v
			}
		}
		r.Chars = append(r.Chars, tc)
	}
	t.pending = r
}

// executed is called by the sim when it starts an action
func (t *tracer) executed(f int, a action.Action) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if a == action.ActionSwap {
		t.swapF = f
	}
	if t.pending != nil && t.pending.ExecF == nil {
		t.pending.ExecF = &f
	}
}

func (t *tracer) flush() {
	if t.pending == nil {
		return
	}
	b, err := json.Marshal(t.pending)
	if err == nil {
		t.w.Write(b)
		t.w.WriteByte('\n')
	}
	t.pending = nil
}

func (t *tracer) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	t.closed = true
	t.flush()
	t.w.Flush()
	t.file.Close()
}

// TraceExec is called by the sim when it starts an action; a no-op unless the trace is on
func (e *Eval) TraceExec(f int, a action.Action) {
	if e.tr != nil {
		e.tr.executed(f, a)
	}
}

// TraceClose writes the last decision; a no-op unless the trace is on
func (e *Eval) TraceClose() {
	if e.tr != nil {
		e.tr.close()
	}
}

// Tracing reports whether this evaluator writes the decision trace
func (e *Eval) Tracing() bool { return e.tr != nil }
