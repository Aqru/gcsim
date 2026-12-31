// Command flatcheck plays the same fights on gcsim and on the flat engine and compares them hit by hit: frame, character,
// name and damage of every hit; at every action the energy, HP and cooldowns of all, the stamina and the auras of the enemy;
// then the total, the energy and the HP at the end. Equal means equal in every bit.
//
//	python3 cmd/flatcheck/teams.py <seed> <n> teams.json.gz
//	flatcheck -teams teams.json.gz -seed <seed>
//	flatcheck -teams teams.json.gz -seed <seed> -one 17     the first difference of one team
//	flatcheck -teams teams.json.gz -seed <seed> -shrink 17  the same, after cutting the team down to what still differs
//	flatcheck ... -all                                      fail if a port was in no fight
//	flatcheck -ports > cmd/flatcheck/ports.json              after a new port, see ports.py
//	flatcheck ... -cover cover.json                         add what was played to a file, -report cover.json says what is thin
//
// It fails if a fight differs, if a port is off because gcsim has changed since, or if fewer teams than -min were played.
package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/gcs/parser"
	"github.com/genshinsim/gcsim/pkg/simulation"
)

var charRe = regexp.MustCompile(`(?m)^\s*(\w+) char lvl`)

// record is all that happened in a fight. Lines are kept only when somebody is going to read them.
type record struct {
	hash  uint64
	keep  bool
	lines []string
	hits  map[string]bool // character and name of the hits, for the coverage; nil = not asked for
}

func (r *record) mix(x uint64) { r.hash = (r.hash ^ x) * 1099511628211; r.hash ^= r.hash >> 29 }

func (r *record) hit(f, char int, abil string, dmg float64) {
	if r.hits != nil {
		r.hits[fmt.Sprint(char, " ", abil)] = true
	}
	r.mix(uint64(f))
	r.mix(uint64(char))
	r.mix(math.Float64bits(dmg))
	for _, b := range []byte(abil) {
		r.mix(uint64(b))
	}
	if r.keep {
		r.lines = append(r.lines, fmt.Sprintf("%5d  %d  %s  %v", f, char, abil, dmg))
	}
}

// state is what an action finds: energy, HP and cooldowns of all four, the stamina, the auras of the enemy.
type state struct {
	chars [info.MaxChars][4]float64
	stam  float64
	auras [9]float64
}

func (r *record) act(f, char int, a action.Action, s *state) {
	r.mix(uint64(f)<<16 | uint64(char)<<8 | uint64(a))
	for i := range s.chars {
		for _, x := range s.chars[i] {
			r.mix(math.Float64bits(x))
		}
	}
	r.mix(math.Float64bits(s.stam))
	for _, x := range s.auras {
		r.mix(math.Float64bits(x))
	}
	if r.keep {
		r.lines = append(r.lines, fmt.Sprintf("%5d  %d  do %v  %v", f, char, a, *s))
	}
}

func (r *record) char(energy, hp float64) {
	r.mix(math.Float64bits(energy))
	r.mix(math.Float64bits(hp))
	if r.keep {
		r.lines = append(r.lines, fmt.Sprintf("  end  energy %v  hp %v", energy, hp))
	}
}

// A script error ends a fight on both engines. What happened before it does not count: such a job is always answered by gcsim.
func (r *record) failed() { r.hash = 1 }

type team struct {
	file *ast.File
	list *info.ActionList
	prog ast.Node
}

func parse(cfg string) (*team, error) {
	file := ast.NewFile()
	list, prog, err := parser.New(file, cfg).Parse()
	if err != nil {
		return nil, err
	}
	list.Settings.CollectStats = []string{"overview"}
	return &team{file, list, prog}, nil
}

func (t *team) build(seed int64) (*simulation.Simulation, *core.Core, *info.ActionList, error) {
	cfg := t.list.Copy()
	c, err := simulation.NewCore(seed, false, cfg)
	if err != nil {
		return nil, nil, nil, err
	}
	ev, err := eval.NewEvaluator(t.file, t.prog, c)
	if err != nil {
		return nil, nil, nil, err
	}
	s, err := simulation.New(cfg, ev, c)
	return s, c, cfg, err
}

func (t *team) gcsim(seed int64, r *record) error {
	s, c, _, err := t.build(seed)
	if err != nil {
		return err
	}
	defer c.Release()
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		a := args[1].(*info.AttackEvent)
		r.hit(c.F, a.Info.ActorIndex, a.Info.Abil, args[2].(float64))
	}, "flatcheck-hit")
	c.Events.Subscribe(event.OnActionExec, func(args ...any) {
		var x state
		for i, ch := range c.Player.Chars() {
			x.chars[i] = [4]float64{ch.Energy, ch.CurrentHPRatio(), float64(ch.Cooldown(action.ActionSkill)), float64(ch.Cooldown(action.ActionBurst))}
		}
		x.stam = c.Player.Stam
		e := c.Combat.Enemy(0).(info.Reactable)
		for i, m := range auraKeys {
			if d := e.GetAuraDurability(m); d >= info.ZeroDur {
				x.auras[i] = float64(d)
			}
		}
		r.act(c.F, args[0].(int), args[1].(action.Action), &x)
	}, "flatcheck-act")
	if seed%2 == 0 {
		watchGcsim(c, r)
	}
	if _, err := s.Run(); err != nil {
		r.failed()
		return nil
	}
	r.mix(uint64(c.F))
	r.mix(math.Float64bits(c.Combat.TotalDamage))
	for _, ch := range c.Player.Chars() {
		r.char(ch.Energy, ch.CurrentHPRatio())
	}
	return nil
}

// flat plays the fight twice on one team: what one fight leaves behind must not reach the next.
func (t *team) flat(seed int64, r *record) error {
	_, c, cfg, err := t.build(0)
	if err != nil {
		return err
	}
	defer c.Release()
	s, err := flat.New(c, cfg, t.prog)
	if err != nil {
		return err
	}
	defer s.Release()
	s.OnEnemyDamage(func(h *flat.Hit) { r.hit(s.F, h.ActorIndex, h.Abil, h.Dmg) })
	s.OnAct = r.actOf(s)
	if seed%2 == 0 { // every other fight with a tape on it
		watchFlat(s, r)
	}
	_, _ = s.Run(seed + 1) // only its traces matter
	clear(r.hits)
	*r = record{hash: seed0, keep: r.keep, hits: r.hits}
	if _, err := s.Run(seed); err != nil {
		r.failed()
		return nil
	}
	r.mix(uint64(s.F))
	r.mix(math.Float64bits(s.Total))
	for _, ch := range s.Chars {
		r.char(ch.Energy, ch.HPRatio())
	}
	return nil
}

func (r *record) actOf(s *flat.Sim) func(int, action.Action) {
	return func(char int, a action.Action) {
		var x state
		for i, c := range s.Chars {
			x.chars[i] = [4]float64{c.Energy, c.HPRatio(), float64(c.Cooldown(action.ActionSkill)), float64(c.Cooldown(action.ActionBurst))}
		}
		x.stam, x.auras = s.Stam(), s.EnemyAuras()
		r.act(s.F, char, a, &x)
	}
}

// in the order of the flat engine
var auraKeys = [...]info.ReactionModKey{
	info.ReactionModKeyElectro, info.ReactionModKeyPyro, info.ReactionModKeyCryo, info.ReactionModKeyHydro, info.ReactionModKeyBurningFuel,
	info.ReactionModKeyDendro, info.ReactionModKeyQuicken, info.ReactionModKeyFrozen, info.ReactionModKeyBurning,
}

const seed0 = 14695981039346656037

// verdict of one team: refused says why the flat engine did not take it.
type verdict struct {
	same    bool
	refused string
	err     error
	a, b    record
	list    *info.ActionList
}

func play(cfg string, seed int64, keep bool) (v verdict) { //nolint:nonamedreturns // set after a panic
	v = verdict{a: record{hash: seed0, keep: keep}, b: record{hash: seed0, keep: keep}}
	defer func() {
		if r := recover(); r != nil {
			v.err = fmt.Errorf("panic: %v", r)
		}
	}()
	t, err := parse(cfg)
	if err != nil {
		v.refused = "gcsim cannot read it: " + err.Error()
		return v
	}
	v.list = t.list
	if cover != nil {
		v.b.hits = map[string]bool{}
	}
	if err := t.flat(seed, &v.b); err != nil {
		var u flat.Unsupported
		if errors.As(err, &u) {
			v.refused = err.Error()
		} else {
			v.err = err
		}
		return v
	}
	if v.err = t.gcsim(seed, &v.a); v.err == nil {
		v.same = v.a.hash == v.b.hash
	}
	return v
}

func names(cfg string) string {
	var out []string
	for _, m := range charRe.FindAllStringSubmatch(cfg, -1) {
		out = append(out, m[1])
	}
	return strings.Join(out, " ")
}

func read(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	var cfgs []string
	return cfgs, json.NewDecoder(z).Decode(&cfgs)
}

// showOne prints the last lines both engines agree on and what each of them did next.
func showOne(cfg string, v *verdict) {
	fmt.Println(cfg)
	i := 0
	for i < len(v.a.lines) && i < len(v.b.lines) && v.a.lines[i] == v.b.lines[i] {
		i++
	}
	if v.same || v.refused != "" || v.err != nil {
		fmt.Println(strings.Join(v.a.lines[max(0, len(v.a.lines)-8):], "\n"))
		fmt.Println("same:", v.same, "refused:", v.refused, "error:", v.err)
		return
	}
	next := func(l []string) string { return strings.Join(l[i:min(i+4, len(l))], "\n") }
	fmt.Printf("same up to\n%s\ngcsim\n%s\nflat\n%s\n", strings.Join(v.a.lines[max(0, i-4):i], "\n"), next(v.a.lines), next(v.b.lines))
}

func main() {
	path := flag.String("teams", "", "configs, a gzipped JSON list")
	seed := flag.Int64("seed", 1, "of the first team, the next one gets the next seed")
	one := flag.Int("one", -1, "only this team, and show where the engines part")
	least := flag.Int("min", 1, "fail if the flat engine took fewer teams")
	why := flag.Bool("why", false, "count the reasons of the teams that were refused")
	small := flag.Int("shrink", -1, "cut this team down while it still differs, then show it as -one does")
	coverTo := flag.String("cover", "", "JSON file to add the coverage of this run to")
	report := flag.String("report", "", "print what is thin in a coverage file, nothing else")
	ask := flag.Bool("differs", false, "for -shrink: the config on stdin, true or false on stdout")
	flag.BoolVar(&flat.PlayStale, "stale", false, "also play ports whose gcsim code has changed: the check before a new stamp")
	all := flag.Bool("all", false, "fail if a port was in no fight")
	ports := flag.Bool("ports", false, "print the list of the ports for teams.py, nothing else")
	flag.Parse()
	if *ports {
		_, _ = os.Stdout.Write(portsJSON())
		return
	}
	if *ask {
		cfg, _ := io.ReadAll(os.Stdin)
		fmt.Print(differs(string(cfg), *seed))
		return
	}
	if *report != "" {
		c, err := readCoverage(*report)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		c.report(os.Stdout)
		return
	}
	cfgs, err := read(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *small >= 0 {
		s := *seed + int64(*small)
		cfg := shrink(cfgs[*small], func(cfg string) bool { return differsApart(cfg, s) })
		v := play(cfg, s, true)
		showOne(cfg, &v)
		return
	}
	if *coverTo != "" {
		if cover, err = readCoverage(*coverTo); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if *all && cover == nil {
		cover = &coverage{Refused: map[string]int{}, Seen: map[string]map[string]int{}}
	}
	if *one >= 0 {
		v := play(cfgs[*one], *seed+int64(*one), true)
		showOne(cfgs[*one], &v)
		return
	}
	res := make([]verdict, len(cfgs))
	var wg sync.WaitGroup
	next := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				v := play(cfgs[i], *seed+int64(i), false)
				cover.add(&v)
				v.list, v.b.hits = nil, nil
				res[i] = v
			}
		}()
	}
	for i := range cfgs {
		next <- i
	}
	close(next)
	wg.Wait()

	played, bad := 0, 0
	refused := map[string]int{}
	for i, v := range res {
		switch {
		case v.refused != "":
			refused[v.refused]++
			if strings.Contains(v.refused, "has changed since") {
				bad++
			}
		case v.err != nil:
			bad++
			fmt.Printf("team %d (%s): %v\n", i, names(cfgs[i]), v.err)
		default:
			played++
			if !v.same {
				bad++
				fmt.Printf("team %d (%s) differs, look at it with -one %d\n", i, names(cfgs[i]), i)
			}
		}
	}
	for _, k := range slices.SortedFunc(maps.Keys(refused), func(a, b string) int { return refused[b] - refused[a] }) {
		if *why || strings.Contains(k, "has changed since") {
			fmt.Println(refused[k], k)
		}
	}
	if *coverTo != "" {
		if err := cover.write(*coverTo); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if *all {
		for _, p := range cover.unplayed() {
			bad++
			fmt.Println("in no fight:", p)
		}
	}
	fmt.Printf("%d teams, %d on the flat engine, %d bad\n", len(cfgs), played, bad)
	if bad > 0 || played < *least {
		os.Exit(1)
	}
}
