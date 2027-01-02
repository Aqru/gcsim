// Package effects reads the effects of a place in the game, such as a blessing of the Imaginarium Theater or a disorder of the Spiral
// Abyss, from the params of a character. An effect is what it listens to, when it may work and what it gives. The numbers and the names
// of reactions are in the config, so a new season needs no new build. pkg/simulation/effects.go and pkg/flat/effects.go play them.
//
//	fischl char lvl=90/90 cons=0 talent=9,9,9 +params=[fx1_on_overload=1,fx1_enemy=1,fx1_sec=12,fx1_stacks=4,fx1_res_pyro=5,
//	  fx1_res_electro=5,fx2_on_hit=1,fx2_of_electro=1,fx2_while=1,fx2_wait=240,fx2_blow=10886,fx2_blow_pyro=1];
//
// Effects belong to the team and have numbers from 1 without gaps, all on one character. Percents are whole, with tenths=1 they are tenths of
// one. Times are frames except _sec.
// An effect may point only at those before it, and those before it hear of an event first.
//
// What it listens to, any of: on_<reaction> (see Reactions), on_hit (DMG to an opponent), on_heal, on_swap, on_core (a Dendro Core has
// appeared), on_harmony (Moondrift Harmony), on_debt (the Bond of Life changes), on_skill, on_burst, on_dash, on_jump (the active character
// starts it), after=k (a blow of effect k has landed), every=frames while effect k of while=k is on. With none of them the effect is always
// on, or while the one of while=k is.
//
// When: by_<element> the character is of it (who reacts, hits, comes to the field or is healed), active or offfield the character is,
// of_<element> and of_<kind> the hit is (see Kinds), crit, shielded the active character is, polestar it is in a Polestar Field, quickened or
// burning the opponent is, while=k effect k is on, full=1 has all its stacks. wait frames between two times, cdof=k the wait is that of
// effect k, need=n every n-th time, gap frames between the times that count, pick=frames a Crystallize waits for the next multiple of it,
// when its shards are collected.
//
// Stacks: sec seconds and stacks at most, enemy=1 each opponent has its own, group=g effects of a group have stacks at most together,
// lag=frames before a stack comes. wait of an effect with enemy=1 is for each opponent its own.
//
// What it gives for each stack, or once with flat=1: res_<element> RES taken off the opponent, dmg and cdmg (DMG bonus and CRIT DMG) for
// hits to_<element> and to_<kind>, react_<kind> reaction bonus, stat_<stat> to the characters for_<element>, for_active, for_shielded.
//
// What it does at once: energy to everybody, energy_active, heal percent of max HP to the active one, cores=1 one more Dendro Core, adds=k
// brings a stack of effect k, takes=k takes one, spend=k takes all of them, blow damage before RES, with no DEF and CRIT: blow + blow_stack
// for each stack of effect per=k + blow_em for each point of the highest Elemental Mastery, and blow_each percent of it more for each
// character of each_<element> in the team; blow_<element>, without one it is True DMG; times, apart frames, delay frames. pool=n keeps up
// to n HP of healing from this moment to the blow, which gets pool_part percent of it and pool_stack for each stack of per.
package effects

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	prefix = "fx"
	// Max is how many effects a team may have.
	Max = 24
	// Radius is the circle of a blow around the opponent.
	Radius = 6
	// Abil is the name of the blows, before the number of the effect.
	Abil = "Effect "
)

// Reactions are the names after on_, with the element of a shard for Crystallize.
var Reactions = []struct {
	Name  string
	Event event.Event
}{
	{"overload", event.OnOverload}, {"superconduct", event.OnSuperconduct}, {"melt", event.OnMelt}, {"vaporize", event.OnVaporize},
	{"frozen", event.OnFrozen}, {"electrocharged", event.OnElectroCharged}, {"shatter", event.OnShatter},
	{"swirl_hydro", event.OnSwirlHydro}, {"swirl_cryo", event.OnSwirlCryo}, {"swirl_electro", event.OnSwirlElectro}, {"swirl_pyro", event.OnSwirlPyro},
	{"crystallize_hydro", event.OnCrystallizeHydro}, {"crystallize_cryo", event.OnCrystallizeCryo},
	{"crystallize_electro", event.OnCrystallizeElectro}, {"crystallize_pyro", event.OnCrystallizePyro},
	{"aggravate", event.OnAggravate}, {"spread", event.OnSpread}, {"quicken", event.OnQuicken}, {"bloom", event.OnBloom},
	{"burning", event.OnBurning}, {"lunarcharged", event.OnLunarCharged}, {"lunarbloom", event.OnLunarBloom},
	{"lunarcrystallize", event.OnLunarCrystallize}, {"stellarconduct", event.OnStellarConduct}, {"stellarswirl", event.OnStellarSwirl},
}

// Acts are the names after on_ for what the active character does.
var Acts = []struct {
	Name   string
	Action action.Action
}{{"skill", action.ActionSkill}, {"burst", action.ActionBurst}, {"dash", action.ActionDash}, {"jump", action.ActionJump}}

func tags(all ...attacks.AttackTag) func(attacks.AttackTag) bool {
	return func(t attacks.AttackTag) bool {
		for _, x := range all {
			if t == x {
				return true
			}
		}
		return false
	}
}

// Kinds are the names of hits after of_, to_ and react_.
var Kinds = map[string]func(attacks.AttackTag) bool{
	"normal":           tags(attacks.AttackTagNormal),
	"charged":          tags(attacks.AttackTagExtra),
	"plunge":           tags(attacks.AttackTagPlunge),
	"skill":            tags(attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold),
	"burst":            tags(attacks.AttackTagElementalBurst),
	"overload":         tags(attacks.AttackTagOverloadDamage),
	"superconduct":     tags(attacks.AttackTagSuperconductDamage),
	"electrocharged":   tags(attacks.AttackTagECDamage),
	"swirl":            tags(attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro),
	"burning":          tags(attacks.AttackTagBurningDamage),
	"bloom":            tags(attacks.AttackTagBloom, attacks.AttackTagBountifulCore),
	"burgeon":          tags(attacks.AttackTagBurgeon),
	"hyperbloom":       tags(attacks.AttackTagHyperbloom),
	"lunarcharged":     tags(attacks.AttackTagReactionLunarCharge, attacks.AttackTagDirectLunarCharged),
	"lunarbloom":       tags(attacks.AttackTagDirectLunarBloom),
	"lunarcrystallize": tags(attacks.AttackTagReactionLunarCrystallize, attacks.AttackTagDirectLunarCrystallize),
	"stellarconduct":   tags(attacks.AttackTagDirectStellarConduct),
	"stellarswirl":     tags(attacks.AttackTagReactionStellarSwirl, attacks.AttackTagDirectStellarSwirl),
}

var elements = map[string]attributes.Element{
	"pyro": attributes.Pyro, "hydro": attributes.Hydro, "electro": attributes.Electro, "cryo": attributes.Cryo,
	"anemo": attributes.Anemo, "geo": attributes.Geo, "dendro": attributes.Dendro, "physical": attributes.Physical,
}

var statNames = map[string]attributes.Stat{
	"atk": attributes.ATKP, "hp": attributes.HPP, "def": attributes.DEFP, "em": attributes.EM, "er": attributes.ER, "heal": attributes.Heal,
	"cr": attributes.CR, "cd": attributes.CD, "dmg": attributes.DmgP, "pyro": attributes.PyroP, "hydro": attributes.HydroP,
	"electro": attributes.ElectroP, "cryo": attributes.CryoP, "anemo": attributes.AnemoP, "geo": attributes.GeoP,
	"dendro": attributes.DendroP, "physical": attributes.PhyP,
}

type (
	// Elements is a set; an empty one has everything in it.
	Elements uint32

	// Hits tells which hits are meant: one of the elements, and one of the kinds.
	Hits struct {
		Elements Elements
		kinds    []func(attacks.AttackTag) bool
	}

	Res struct {
		Element attributes.Element
		Value   float64
	}

	Stat struct {
		Stat  attributes.Stat
		Value float64
	}

	// React is a reaction bonus: amp is set for Melt and Vaporize, which have no hit of their own.
	React struct {
		Value float64
		amp   info.ReactionType
		kind  func(attacks.AttackTag) bool
	}

	// Effect is one of them. Numbers of other effects are their places in the list, -1 for none.
	Effect struct {
		Reactions                            []int // places in Reactions
		Hit, Heal, Swap, Core, Harmony, Debt bool
		Acts                                 []int // places in Acts
		After, Every                         int
		By                                   Elements
		Active, OffField, Crit, Shielded     bool
		Quickened, Burning, Polestar         bool
		Of                                   Hits
		While, CDOf                          int
		Full                                 bool
		Wait, Need, Gap, Pick                int
		Dur, Stacks, Group, Lag              int
		Enemy                                bool
		Flat                                 bool
		Res                                  []Res
		Dmg, CDmg                            float64
		To                                   Hits
		React                                []React
		Stats                                []Stat
		For                                  Elements
		ForActive, ForShielded               bool
		Energy, EnergyActive, HealPart       float64
		Cores                                bool
		Adds, Takes, Spend, Per              int
		Blow, BlowStack, BlowEM, BlowEach    float64
		Each                                 Elements
		Element                              attributes.Element
		Times, Apart, Delay                  int
		Pool, PoolPart, PoolStack            float64
		listens                              bool
	}
)

func (s Elements) Has(e attributes.Element) bool { return s == 0 || s>>uint(e)&1 != 0 }

func (h *Hits) Match(e attributes.Element, t attacks.AttackTag) bool {
	if !h.Elements.Has(e) {
		return false
	}
	for _, f := range h.kinds {
		if f(t) {
			return true
		}
	}
	return len(h.kinds) == 0
}

// Match tells whether the bonus is for this hit.
func (r *React) Match(t attacks.AttackTag, amp info.ReactionType) bool {
	if r.amp != "" {
		return r.amp == amp
	}
	return r.kind(t)
}

// Listens tells that something must happen first.
func (e *Effect) Listens() bool { return e.listens }

// Holds tells that the effect has stacks of its own.
func (e *Effect) Holds() bool { return e.listens && e.Stacks > 0 }

// HasBlow tells that it deals damage at once.
func (e *Effect) HasBlow() bool {
	return e.Blow != 0 || e.BlowStack != 0 || e.BlowEM != 0 || e.Pool != 0
}

// IsParam tells whether a param of a character is for an effect.
func IsParam(name string) bool {
	_, _, ok := split(name)
	return ok
}

func split(name string) (n int, rest string, ok bool) {
	rest, ok = strings.CutPrefix(name, prefix)
	if !ok {
		return 0, "", false
	}
	num, rest, ok := strings.Cut(rest, "_")
	n, err := strconv.Atoi(num)
	return n, rest, ok && err == nil
}

// Of reads the effects of a team: nil if it has none.
func Of(profiles []info.CharacterProfile) ([]Effect, error) {
	var from map[string]int
	for i := range profiles {
		for k := range profiles[i].Params {
			if IsParam(k) {
				if from != nil {
					return nil, fmt.Errorf("effects are on two characters, the second is %v", profiles[i].Base.Key)
				}
				from = profiles[i].Params
				break
			}
		}
	}
	return Parse(from)
}

// Parse reads the effects from params, whose other names it does not touch.
func Parse(params map[string]int) ([]Effect, error) {
	byNumber := map[int]map[string]int{}
	for k, v := range params {
		n, rest, ok := split(k)
		if !ok {
			continue
		}
		if n < 1 || n > Max {
			return nil, fmt.Errorf("%v: effects have numbers from 1 to %v", k, Max)
		}
		if byNumber[n] == nil {
			byNumber[n] = map[string]int{}
		}
		byNumber[n][rest] = v
	}
	var all []Effect
	for n := 1; n <= len(byNumber); n++ {
		p := byNumber[n]
		if p == nil {
			return nil, fmt.Errorf("there is no %v%v, but effects after it", prefix, n)
		}
		e, err := parse(p, all)
		if err != nil {
			return nil, fmt.Errorf("%v%v: %w", prefix, n, err)
		}
		all = append(all, e)
	}
	return all, nil
}

func parse(p map[string]int, before []Effect) (Effect, error) {
	e := Effect{After: -1, While: -1, CDOf: -1, Adds: -1, Takes: -1, Spend: -1, Per: -1, Element: attributes.NoElement}
	known := map[string]bool{}
	take := func(name string) int {
		known[name] = true
		return p[name]
	}
	var err error
	effect := func(name string) int {
		k := take(name)
		if k < 0 || k > len(before) {
			err = fmt.Errorf("%v=%v is not an effect before it", name, k)
			return -1
		}
		return k - 1
	}
	hundred := 100.0
	if take("tenths") != 0 {
		hundred = 1000
	}
	percent := func(name string) float64 { return float64(take(name)) / hundred }
	set := func(name string) (s Elements) {
		for x, ele := range elements {
			if take(name+x) != 0 {
				s |= 1 << uint(ele)
			}
		}
		return s
	}
	hits := func(name string) Hits {
		h := Hits{Elements: set(name)}
		for x, f := range Kinds {
			if take(name+x) != 0 {
				h.kinds = append(h.kinds, f)
			}
		}
		return h
	}

	for i, r := range Reactions {
		if take("on_"+r.Name) != 0 {
			e.Reactions = append(e.Reactions, i)
		}
	}
	for i, a := range Acts {
		if take("on_"+a.Name) != 0 {
			e.Acts = append(e.Acts, i)
		}
	}
	e.Hit, e.Heal, e.Swap = take("on_hit") != 0, take("on_heal") != 0, take("on_swap") != 0
	e.Core, e.Harmony, e.Debt = take("on_core") != 0, take("on_harmony") != 0, take("on_debt") != 0
	e.After, e.Every = effect("after"), take("every")
	e.listens = len(e.Reactions) > 0 || len(e.Acts) > 0 || e.Hit || e.Heal || e.Swap || e.Core || e.Harmony || e.Debt || e.After >= 0 || e.Every > 0

	e.By, e.Of = set("by_"), hits("of_")
	e.Active, e.OffField, e.Crit, e.Shielded = take("active") != 0, take("offfield") != 0, take("crit") != 0, take("shielded") != 0
	e.Quickened, e.Burning, e.Polestar = take("quickened") != 0, take("burning") != 0, take("polestar") != 0
	e.While, e.Full = effect("while"), take("full") != 0
	e.Wait, e.CDOf, e.Need, e.Gap, e.Pick = take("wait"), effect("cdof"), max(take("need"), 1), take("gap"), take("pick")

	sec := take("sec")
	e.Dur, e.Stacks, e.Group, e.Lag, e.Enemy = sec*60, take("stacks"), take("group"), take("lag"), take("enemy") != 0
	if sec > 0 {
		e.Stacks = max(e.Stacks, 1)
	}
	e.Flat = take("flat") != 0

	for _, x := range resOrder {
		if v := percent("res_" + x); v != 0 {
			e.Res = append(e.Res, Res{elements[x], v})
		}
	}
	e.Dmg, e.CDmg, e.To = percent("dmg"), percent("cdmg"), hits("to_")
	for _, x := range reactOrder {
		if v := percent("react_" + x); v != 0 {
			r := React{Value: v, kind: Kinds[x]}
			switch x {
			case "melt":
				r.amp = info.ReactionTypeMelt
			case "vaporize":
				r.amp = info.ReactionTypeVaporize
			}
			e.React = append(e.React, r)
		}
	}
	for _, x := range statOrder {
		if v := take("stat_" + x); v != 0 {
			s := Stat{statNames[x], float64(v) / hundred}
			if x == "em" {
				s.Value = float64(v)
			}
			e.Stats = append(e.Stats, s)
		}
	}
	e.For, e.ForActive, e.ForShielded = set("for_"), take("for_active") != 0, take("for_shielded") != 0

	e.Energy, e.EnergyActive, e.HealPart = float64(take("energy")), float64(take("energy_active")), percent("heal")
	e.Cores, e.Adds, e.Takes, e.Spend = take("cores") != 0, effect("adds"), effect("takes"), effect("spend")
	e.Blow, e.BlowStack, e.BlowEM, e.Per = float64(take("blow")), float64(take("blow_stack")), float64(take("blow_em")), effect("per")
	e.BlowEach, e.Each = percent("blow_each"), set("each_")
	for x, ele := range elements {
		if take("blow_"+x) != 0 {
			if e.Element != attributes.NoElement {
				err = fmt.Errorf("a blow of two elements")
			}
			e.Element = ele
		}
	}
	e.Times, e.Apart, e.Delay = max(take("times"), 1), take("apart"), take("delay")
	e.Pool, e.PoolPart, e.PoolStack = float64(take("pool")), percent("pool_part"), percent("pool_stack")

	if err != nil {
		return e, err
	}
	for k := range p {
		if !known[k] {
			return e, fmt.Errorf("unknown param %q", k)
		}
	}
	return e, e.check(before)
}

// check refuses what would be played as something else than it says.
func (e *Effect) check(before []Effect) error {
	gives := e.Dmg != 0 || e.CDmg != 0 || len(e.React) > 0 || len(e.Stats) > 0
	atOnce := e.HasBlow() || e.Energy != 0 || e.EnergyActive != 0 || e.HealPart != 0 || e.Cores || e.Adds >= 0 || e.Takes >= 0 || e.Spend >= 0
	onEnemy := e.Enemy || !e.Holds() && e.While >= 0 && before[e.While].Enemy
	switch {
	case e.Stacks > 0 && !e.listens:
		return fmt.Errorf("stacks, but nothing brings them")
	case len(e.Res) > 0 && !e.Enemy:
		return fmt.Errorf("RES is of an opponent: it needs enemy=1")
	case e.Enemy && e.Dur == 0:
		return fmt.Errorf("stacks of an opponent need sec")
	case atOnce && !e.listens:
		return fmt.Errorf("does something at once, but listens to nothing")
	case gives && e.listens && !e.Holds():
		return fmt.Errorf("gives something for no time: it needs sec or stacks")
	case onEnemy && (len(e.React) > 0 || len(e.Stats) > 0):
		return fmt.Errorf("a stat or a reaction bonus does not know the opponent")
	case e.Every > 0 && (e.While < 0 || !before[e.While].Holds() || before[e.While].Enemy):
		return fmt.Errorf("every needs while with an effect of the team that has stacks")
	case e.Full && e.While < 0:
		return fmt.Errorf("full without while")
	case e.While >= 0 && e.Full && !before[e.While].Holds(), e.Per >= 0 && !before[e.Per].Holds(), e.Spend >= 0 && !before[e.Spend].Holds(),
		e.Adds >= 0 && !before[e.Adds].Holds(), e.Takes >= 0 && !before[e.Takes].Holds():
		return fmt.Errorf("points at an effect without stacks")
	case e.After >= 0 && !before[e.After].HasBlow():
		return fmt.Errorf("after an effect without a blow")
	case (e.BlowStack != 0 || e.PoolStack != 0) && e.Per < 0:
		return fmt.Errorf("a number for each stack, but not of what: per")
	case e.Heal && e.HealPart != 0:
		return fmt.Errorf("heals when it heals")
	}
	return nil
}

// The order in which the mods are added is the same in both engines and in every run.
var (
	resOrder   = []string{"pyro", "hydro", "electro", "cryo", "anemo", "geo", "dendro", "physical"}
	reactOrder = []string{"melt", "vaporize", "overload", "superconduct", "electrocharged", "swirl", "burning", "bloom", "burgeon", "hyperbloom",
		"lunarcharged", "lunarbloom", "lunarcrystallize", "stellarconduct", "stellarswirl"}
	statOrder = []string{"atk", "hp", "def", "em", "er", "heal", "cr", "cd", "dmg", "pyro", "hydro", "electro", "cryo", "anemo", "geo", "dendro", "physical"}
)
