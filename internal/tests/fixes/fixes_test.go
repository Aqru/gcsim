// Package fixes checks small character fixes through whole sims.
package fixes

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/simulator"
)

type member struct {
	name, weapon string
	cons         int
	talent       string
	em           int
	params       string
}

type run struct {
	c    *core.Core
	hits []info.AttackEvent
}

// play runs script on the given number of enemies; the first member is active, tick (optional) sees every frame.
func play(t *testing.T, team []member, enemies int, spread float64, script string, tick func(*core.Core)) run {
	t.Helper()
	var sb strings.Builder
	for _, m := range team {
		if m.talent == "" {
			m.talent = "10,10,10"
		}
		if m.params != "" {
			m.params = fmt.Sprintf(" +params=[%v]", m.params)
		}
		fmt.Fprintf(&sb, "%v char lvl=90/90 cons=%v talent=%v%v;\n", m.name, m.cons, m.talent, m.params)
		fmt.Fprintf(&sb, "%v add weapon=\"%v\" refine=1 lvl=1/20;\n%v add stats em=%v er=1;\n", m.name, m.weapon, m.name, m.em)
	}
	sb.WriteString("options iteration=1 duration=30 swap_delay=12;\n")
	for i := range enemies {
		fmt.Fprintf(&sb, "target lvl=100 resist=0.1 radius=1 pos=%v,2;\n", float64(i)*spread)
	}
	fmt.Fprintf(&sb, "energy every interval=30,31 amount=10;\nactive %v;\n%v", team[0].name, script)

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
	r := run{c: c}
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		r.hits = append(r.hits, *args[1].(*info.AttackEvent))
	}, "test-hits")
	if tick != nil {
		c.Events.Subscribe(event.OnTick, func(...any) { tick(c) }, "test-tick")
	}
	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r run) named(prefix string) []info.AttackEvent {
	var out []info.AttackEvent
	for _, h := range r.hits {
		if strings.HasPrefix(h.Info.Abil, prefix) {
			out = append(out, h)
		}
	}
	return out
}

func TestRazorC6CritNeedsC6(t *testing.T) {
	const script = "razor skill, burst, attack:4;"
	for cons, want := range map[int]bool{0: false, 6: true} {
		seen := false
		play(t, []member{{name: "razor", weapon: "wastergreatsword", cons: cons}, {name: "fischl", weapon: "huntersbow"}}, 1, 0.3, script,
			func(c *core.Core) {
				seen = seen || c.Player.Chars()[0].Stat(attributes.CD) > 0.99
			})
		if seen != want {
			t.Errorf("C%v: crit bonus seen = %v, want %v", cons, seen, want)
		}
	}
}

func TestMizukiC6CritIsCapped(t *testing.T) {
	base, top := math.Inf(1), 0.0
	for _, em := range []int{0, 1500} {
		play(t, []member{{name: "mizuki", weapon: "apprenticesnotes", cons: 6, em: em}}, 1, 0.3, "mizuki attack;", func(c *core.Core) {
			cd := c.Player.Chars()[0].Stat(attributes.CD)
			base, top = min(base, cd), max(top, cd)
		})
	}
	if got := top - base; math.Abs(got-0.8) > 1e-6 {
		t.Errorf("crit DMG between 0 and 1500 EM grows by %v, want the 0.8 cap", got)
	}
}

func TestNeuvilletteA4FromTheFirstHit(t *testing.T) {
	const script = "neuvillette skill; wait(60);"
	for hp, want := range map[string]float64{"": 0.3, "start_hp%=50": 0.12, "start_hp%=20": 0} {
		h := play(t, []member{{name: "neuvillette", weapon: "apprenticesnotes", params: hp}}, 1, 0.3, script, nil).named("O Tears, I Shall Repay")
		if len(h) != 1 {
			t.Fatalf("%q: %v hits, want 1", hp, len(h))
		}
		if got := h[0].Snapshot.Stats[attributes.HydroP]; math.Abs(got-want) > 1e-6 {
			t.Errorf("%q: Hydro DMG bonus of the first hit %v, want %v", hp, got, want)
		}
	}
}

func TestKleeAndAlbedoAreHexerei(t *testing.T) {
	r := play(t, []member{{name: "klee", weapon: "apprenticesnotes"}, {name: "albedo", weapon: "dullblade"}}, 1, 0.3, "klee attack;", nil)
	if got := r.c.Player.GetHexereiCount(); got != 2 {
		t.Errorf("Hexerei characters: %v, want 2", got)
	}
}

func TestChascaC6InstantVolleyLoadsAllBullets(t *testing.T) {
	r := play(t, []member{{name: "chasca", weapon: "huntersbow", cons: 6}, {name: "bennett", weapon: "dullblade"}}, 1, 0.3,
		"chasca skill, aim[bullets=4], aim[bullets=4], aim[bullets=4];", nil)
	if len(r.hits) == 0 {
		t.Error("no hits")
	}
}

func TestVentiPlungesAfterHoldSkill(t *testing.T) {
	r := play(t, []member{{name: "venti", weapon: "huntersbow"}}, 1, 0.3, "venti skill[hold=1], high_plunge;", nil)
	if len(r.named("High Plunge")) == 0 {
		t.Error("no plunge hit")
	}
}

func TestBurstUsesBurstTalent(t *testing.T) {
	for _, x := range []struct{ name, weapon, abil string }{
		{"sigewinne", "huntersbow", "Super Saturated Syringing"},
		{"alhaitham", "dullblade", "Particular Field"},
	} {
		dmg := func(talent string) float64 {
			r := play(t, []member{{name: x.name, weapon: x.weapon, talent: talent, em: 100}}, 1, 0.3, x.name+" burst;", nil)
			h := r.named(x.abil)
			if len(h) == 0 {
				t.Fatalf("%v: no burst hits", x.name)
			}
			return h[0].Info.FlatDmg
		}
		if low, high := dmg("1,1,10"), dmg("10,10,10"); low != high {
			t.Errorf("%v: burst flat damage follows another talent: %v and %v", x.name, low, high)
		}
	}
}

// Each attack may grow only with the talent whose description lists it.
func TestSpecialAttacksUseTheirOwnTalent(t *testing.T) {
	for _, tc := range []struct {
		name, weapon, script, hit string
		own, other                string
	}{
		{"mavuika", "wastergreatsword", "mavuika skill[hold=1], attack:2;", "Flamestrider Normal", "1,10,1", "10,1,10"},
		{"iansan", "beginnersprotector", "iansan skill, charge;", "Swift Stormflight", "10,1,1", "1,10,10"},
	} {
		mult := func(talent string) float64 {
			h := play(t, []member{{name: tc.name, weapon: tc.weapon, talent: talent}}, 1, 0.3, tc.script, nil).named(tc.hit)
			if len(h) == 0 {
				t.Fatalf("%v: %q did not hit", tc.name, tc.hit)
			}
			return h[0].Info.Mult
		}
		low := mult("1,1,1")
		if got := mult(tc.own); got <= low {
			t.Errorf("%v: %q does not grow with its own talent: %v at level 10, %v at level 1", tc.name, tc.hit, got, low)
		}
		if got := mult(tc.other); got != low {
			t.Errorf("%v: %q changes with another talent: %v, want %v", tc.name, tc.hit, got, low)
		}
	}
}

func TestOroronHitsFourEnemies(t *testing.T) {
	// Hypersense comes from Nightsoul damage of a teammate
	r := play(t, []member{{name: "ororon", weapon: "huntersbow"}, {name: "mavuika", weapon: "wastergreatsword"}, {name: "xilonen", weapon: "dullblade"}}, 5, 3,
		"ororon skill; xilonen skill; mavuika skill, burst, attack:3;", nil)
	frames := map[int]int{}
	for _, h := range r.named("Hypersense") {
		frames[h.SourceFrame]++
	}
	if len(frames) == 0 {
		t.Fatal("no Hypersense with 5 enemies")
	}
	for f, n := range frames {
		if n > 4 {
			t.Errorf("frame %v: %v hits", f, n)
		}
	}
}

func TestXinyanKeepsLevelThreeShield(t *testing.T) {
	pulses := 0
	r := play(t, []member{{name: "xinyan", weapon: "wastergreatsword"}}, 3, 0.3, "xinyan skill, attack:4;", func(c *core.Core) {
		if c.Player.Shields.Get(shield.XinyanSkill) != nil {
			pulses++
		}
	})
	if pulses == 0 || len(r.named("Sweeping Fervor (DoT)")) == 0 {
		t.Errorf("no pyro pulses with 3 enemies hit, shield frames %v", pulses)
	}
}

func TestJahodaRobotsHitWithoutPyro(t *testing.T) {
	r := play(t, []member{{name: "jahoda", weapon: "huntersbow"}, {name: "barbara", weapon: "apprenticesnotes"}, {name: "flins", weapon: "dullblade"}}, 1, 0.3,
		"barbara skill, attack; jahoda burst; barbara attack:8;", nil)
	h := r.named("Purrsonal Coordinated Assistance Robot DMG")
	if len(h) == 0 {
		t.Fatal("no robot hits")
	}
	if h[0].Info.FlatDmg == 0 {
		t.Error("robots deal 0 damage without Pyro in the party")
	}
}

func TestAmberC6LastsTenSeconds(t *testing.T) {
	frames := 0
	play(t, []member{{name: "amber", weapon: "huntersbow", cons: 6}, {name: "barbara", weapon: "apprenticesnotes"}}, 1, 0.3, "amber burst; delay(1200);", func(c *core.Core) {
		if c.Player.Chars()[1].StatModIsActive("amber-c6") {
			frames++
		}
	})
	if frames < 590 || frames > 610 {
		t.Errorf("C6 lasts %v frames, want about 600", frames)
	}
}

func TestVaresaFreeSkillExpiry(t *testing.T) {
	play(t, []member{{name: "varesa", weapon: "apprenticesnotes"}}, 1, 0.3,
		"while 1 { if .varesa.skill.ready { varesa skill; } varesa charge, high_plunge[collision=1]; if .varesa.burst.ready { varesa burst; } }", nil)
}

func TestEulaBurstRefreshesGrimheart(t *testing.T) {
	// The stack of the first E runs out after 18s. The burst adds the second one and must restart the timer of both.
	r := play(t, []member{{name: "eula", weapon: "wastergreatsword"}}, 1, 0.3,
		"eula skill; delay(840); eula burst; delay(180); eula skill[hold=1]; delay(200);", nil)
	if len(r.named("Icetide (Lightfall)")) == 0 {
		t.Error("the burst did not refresh a running Grimheart timer: hold E had less than 2 stacks")
	}
}

func TestEmilieScentEveryTwoSeconds(t *testing.T) {
	const key = "lumidouce-scent-cd"
	var made, cds []int
	last := 0
	play(t, []member{{name: "emilie", weapon: "whitetassel"}, {name: "xiangling", weapon: "whitetassel"}}, 1, 0.3,
		"emilie skill; xiangling skill; delay(600);", func(c *core.Core) {
			emilie := c.Player.Chars()[0]
			if exp := emilie.StatusExpiry(key); emilie.StatusIsActive(key) && exp != last {
				last = exp
				made = append(made, c.F)
				cds = append(cds, exp-c.F)
			}
		})
	if len(made) < 3 {
		t.Fatalf("only %v Scents from Burning", len(made))
	}
	// the lamp looks for Burning every 30 frames, so a 1.8s cooldown gives one Scent every 2s
	if gap := made[1] - made[0]; gap != 120 {
		t.Errorf("Scents are %v frames apart, want 120", gap)
	}
	if cds[0] != 108 {
		t.Errorf("Scent cooldown is %v frames, want 108", cds[0])
	}
}

func TestLyneyC2Stacks(t *testing.T) {
	lyney := func(params string) member {
		return member{name: "lyney", weapon: "huntersbow", cons: 2, params: params}
	}
	bennett := member{name: "bennett", weapon: "dullblade"}
	for _, x := range []struct {
		name  string
		team  []member
		frame int
		want  float64
	}{
		{"starts on field", []member{lyney("")}, 130, 0.2},
		{"starts on field with c2_stacks=2", []member{lyney("c2_stacks=2")}, 1, 0.4},
		{"starts off field with c2_stacks=2", []member{bennett, lyney("c2_stacks=2")}, 1, 0.4},
		{"starts off field", []member{bennett, lyney("")}, 130, 0},
	} {
		got := math.NaN()
		play(t, x.team, 1, 0.3, "delay(200);", func(c *core.Core) {
			if c.F == x.frame {
				got = c.Player.Chars()[len(x.team)-1].Stat(attributes.CD) - 0.5
			}
		})
		if math.Abs(got-x.want) > 1e-6 {
			t.Errorf("%v: C2 crit DMG on frame %v is %v, want %v", x.name, x.frame, got, x.want)
		}
	}
}

func TestSandroneA1NeedsFiftyDecodingPower(t *testing.T) {
	// Fagio is charged to 100 and then cools down by 2.5 or 7.5 at a time; the wait picks what is left when E is cast.
	second := func(wait int) float64 {
		r := play(t, []member{{name: "fischl", weapon: "huntersbow"}, {name: "sandrone", weapon: "wastergreatsword"}}, 1, 0.3,
			fmt.Sprintf("fischl attack; sandrone charge[frames=400]; wait(%v); fischl skill; wait(1); sandrone skill; wait(100);", wait), nil)
		h := r.named("Prism Shot")
		if len(h) != 2 {
			t.Fatalf("%v Prism Shots, want 2", len(h))
		}
		return h[1].Info.Mult
	}
	below, exact, above := second(836), second(818), second(715)
	if math.Abs(above/below-4) > 1e-6 {
		t.Errorf("second Prism Shot above and below 50 points: %v and %v, want 4 times more", above, below)
	}
	if exact != above {
		t.Errorf("second Prism Shot at exactly 50 points: %v, want %v as above 50", exact, above)
	}
}

func TestRazorC6CritNotFromOverflow(t *testing.T) {
	// The burst starts with no sigils, so nothing is consumed; four presses inside it overflow them.
	seen := false
	r := play(t, []member{{name: "razor", weapon: "sacrificialgreatsword", cons: 6}, {name: "fischl", weapon: "huntersbow"}}, 1, 0.3,
		"razor burst; while .razor.mods.razor-q { if .razor.skill.ready { razor skill; } razor attack; }",
		func(c *core.Core) {
			seen = seen || c.Player.Chars()[0].Stat(attributes.CD) > 0.99
		})
	if len(r.named("Surge of Lightning")) == 0 {
		t.Fatal("no sigil overflow")
	}
	if seen {
		t.Error("crit bonus after an overflow, want it only after consuming sigils")
	}
}

func TestAlbedoC1RaisesDefense(t *testing.T) {
	for params, want := range map[string]float64{"": 0.5, "hexerei=0": 0} {
		low, high := math.Inf(1), 0.0
		play(t, []member{{name: "albedo", weapon: "dullblade", cons: 1, params: params}}, 1, 0.3, "albedo skill; wait(60);", func(c *core.Core) {
			def := c.Player.Chars()[0].Stat(attributes.DEFP)
			low, high = min(low, def), max(high, def)
		})
		if got := high - low; math.Abs(got-want) > 1e-6 {
			t.Errorf("params %q: the skill gives %v DEF, want %v", params, got, want)
		}
	}
}

func TestAlbedoC6CountsMoondrifts(t *testing.T) {
	seen := false
	r := play(t, []member{
		{name: "albedo", weapon: "dullblade", cons: 6},
		{name: "columbina", weapon: "apprenticesnotes"},
		{name: "zhongli", weapon: "whitetassel"},
	}, 1, 0.3, "albedo skill; zhongli skill; columbina skill, attack:3; albedo attack:5; columbina attack:3; albedo attack:5;", func(c *core.Core) {
		for _, x := range c.Player.Chars() {
			seen = seen || x.StatusIsActive("albedo-c6")
		}
		if c.Player.Shields.Get(shield.Crystallize) != nil {
			t.Fatal("a Crystallize shield is up, the test wants Moondrifts only")
		}
	})
	if len(r.hits) == 0 || !seen {
		t.Error("C6 never became active from Moondrifts")
	}
}

func TestYoimiyaA4IgnoresExpiredStacks(t *testing.T) {
	const wait = 400 // the stacks last 3s
	got := 0.0
	play(t, []member{{name: "yoimiya", weapon: "huntersbow"}, {name: "xiangling", weapon: "whitetassel"}}, 1, 0.3,
		fmt.Sprintf("yoimiya skill, attack:5; delay(%v); yoimiya burst; delay(60);", wait), func(c *core.Core) {
			got = max(got, c.Player.Chars()[1].Stat(attributes.ATKP))
		})
	if math.Abs(got-0.1) > 1e-6 {
		t.Errorf("A4 gives %v ATK, want the plain 0.1", got)
	}
}

func TestHeizouC4NeedsAnIris(t *testing.T) {
	for _, x := range []struct {
		name   string
		script string
		want   float64
	}{
		{"no aura", "heizou burst; wait(60);", 0},
		{"pyro aura", "bennett skill; heizou burst; wait(60);", 9},
	} {
		energy := 0.0
		play(t, []member{{name: "bennett", weapon: "dullblade"}, {name: "heizou", weapon: "apprenticesnotes", cons: 4}}, 1, 0.3, x.script, func(c *core.Core) {
			if c.F == 0 || energy >= 0 && c.F == 1 {
				c.Events.Subscribe(event.OnEnergyChange, func(args ...any) {
					if args[3].(string) == "heizou c4" {
						energy += args[2].(float64)
					}
				}, "test-energy")
			}
		})
		if energy != x.want {
			t.Errorf("%v: C4 gives %v energy, want %v", x.name, energy, x.want)
		}
	}
}

// onFirstTick is a tick func that subscribes to one more event at the start of the sim.
func onFirstTick(e event.Event, f func(args ...any)) func(*core.Core) {
	done := false
	return func(c *core.Core) {
		if !done {
			done = true
			c.Events.Subscribe(e, f, "test-first-tick")
		}
	}
}

func countHeals(message string, f func(amount float64)) func(*core.Core) {
	return onFirstTick(event.OnHeal, func(args ...any) {
		if args[0].(*info.HealInfo).Message == message {
			f(args[2].(float64))
		}
	})
}

func TestBaizhuC6ShieldHeals(t *testing.T) {
	const script = "baizhu burst; wait(300); baizhu skill; wait(600);"
	heals := func(cons int) int {
		n := 0
		play(t, []member{{name: "baizhu", weapon: "apprenticesnotes", cons: cons}}, 1, 0.3, script, countHeals("Seamless Shield Healing", func(float64) { n++ }))
		return n
	}
	if c0, c6 := heals(0), heals(6); c6 <= c0 {
		t.Errorf("shield heals: %v at C6, want more than the %v at C0", c6, c0)
	}
}

func TestBaizhuSkillHealUsesSkillLevel(t *testing.T) {
	heal := func(talent string) float64 {
		sum := 0.0
		play(t, []member{{name: "baizhu", weapon: "apprenticesnotes", talent: talent}}, 1, 0.3, "baizhu skill; wait(200);",
			countHeals("Universal Diagnosis Healing", func(x float64) { sum += x }))
		return sum
	}
	base, skill, burst := heal("1,1,1"), heal("1,10,1"), heal("1,1,10")
	if base == 0 || burst != base || skill <= base {
		t.Errorf("heal %v at level 1, %v with skill 10, %v with burst 10; want only the skill level to matter", base, skill, burst)
	}
}

func TestMualaniA4StackLastsTwentySeconds(t *testing.T) {
	flat := func(script string) float64 {
		h := play(t, []member{{name: "mualani", weapon: "apprenticesnotes"}}, 1, 0.3, script, nil).named("Boomsharka-laka")
		if len(h) != 1 {
			t.Fatalf("%v burst hits, want 1", len(h))
		}
		return h[0].Info.FlatDmg
	}
	const bite = "mualani skill, walk[f=90], attack; "
	none, fresh, stale := flat("mualani burst; wait(200);"), flat(bite+"mualani burst; wait(200);"), flat(bite+"wait(1260); mualani burst; wait(200);")
	if fresh <= none {
		t.Errorf("a fresh stack gives nothing: %v, without it %v", fresh, none)
	}
	if stale != none {
		t.Errorf("a stack older than 20s still counts: %v, want %v", stale, none)
	}
}

func TestTravelerAnemoBurstMultipliers(t *testing.T) {
	r := play(t, []member{{name: "lumineanemo", weapon: "dullblade", talent: "1,1,1"}}, 1, 0.3, "lumineanemo burst; wait(300);", nil)
	h := r.named("Gust Surge")
	if len(h) == 0 {
		t.Fatal("the burst did not hit")
	}
	if got := h[0].Info.Mult; math.Abs(got-0.808) > 1e-6 {
		t.Errorf("tornado multiplier at talent level 1: %v, want 0.808", got)
	}
}

func TestGeoTravelerRockfell(t *testing.T) {
	const script = "aethergeo skill, burst; wait(480); aethergeo skill; wait(480); aethergeo skill, attack, charge; wait(60);"
	for params, want := range map[string]int{"": 2, "true_moon_story_buff=0": 0} {
		n := 0
		for _, h := range play(t, []member{{name: "aethergeo", weapon: "dullblade", params: params}}, 1, 0.3, script, nil).named("Charge") {
			if strings.HasSuffix(h.Info.Abil, "(Rockfell)") && h.Info.Element == attributes.Geo {
				n++
			}
		}
		if n != want {
			t.Errorf("params %q: %v Rockfell hits, want %v", params, n, want)
		}
	}
}

// The travel time of Yelan's dice belongs to one burst: it must not reach later bursts or later sims of the process.
func TestYelanBurstTravelStaysInItsBurst(t *testing.T) {
	yelan := []member{{name: "yelan", weapon: "favoniuswarbow"}}
	// frames between the start of a throw and its first hit
	dice := func(script string) []int {
		var r []int
		last := 0
		seen := map[int]bool{}
		play(t, yelan, 1, 0, script, func(c *core.Core) {
			if last == 0 {
				last = 1
				c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
					a := args[1].(*info.AttackEvent)
					if a.Info.Abil == "Exquisite Throw" && !seen[a.SourceFrame] {
						seen[a.SourceFrame] = true
						r = append(r, c.F-a.SourceFrame)
					}
				}, "test-dice")
			}
		})
		if len(r) == 0 {
			t.Fatal("no dice")
		}
		return r
	}
	all := func(what string, got []int, want int) {
		t.Helper()
		for _, d := range got {
			if d != want {
				t.Fatalf("%v: dice land after %v frames, want %v", what, got, want)
			}
		}
	}
	plain := "yelan burst; while 1 { yelan attack; }"
	all("default", dice(plain), 20)
	all("travel=45", dice("yelan burst[travel=45]; while 1 { yelan attack; }"), 45)
	all("default after travel=45", dice(plain), 20)
}

func TestDurinDarkSkillHitsHaveTheirOwnMultipliers(t *testing.T) {
	h := play(t, []member{{name: "durin", weapon: "dullblade", talent: "1,1,1"}}, 1, 0.3, "durin skill, attack; wait(60);", nil).named("Denial of Darkness")
	want := []float64{0.7224, 0.532, 0.646}
	if len(h) != len(want) {
		t.Fatalf("%v hits, want %v", len(h), len(want))
	}
	for i, w := range want {
		if got := h[i].Info.Mult; math.Abs(got-w) > 1e-3 {
			t.Errorf("hit %v: multiplier %v, want %v", i+1, got, w)
		}
	}
}
