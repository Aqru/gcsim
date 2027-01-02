package simulation

// The Brilliant Blessings of the Imaginarium Theater that gather stacks, with the steps after the Origin. Percents and seconds are in
// the data of the season, so the config has them. The extra hits of some steps are not here: nobody knows what they deal.
//
//	anastasya char lvl=90/90 cons=0 talent=9,9,9 +params=[theater_superconduct=5,theater_superconduct_phys=10,
//	  theater_superconduct_sec=12,theater_superconduct_stacks=6];
//
// theater_superconduct: Superconduct and Stellar-Conduct put a stack of Yielding on the opponent, each takes this many percent of Cryo and
// Electro RES off, and _phys percent of Physical RES, for _sec seconds, up to _stacks.
// Low-Resistance Linkage: _hits=1, Cryo and Electro hits on an opponent with a stack add one too, at most once in _wait frames; each stack
// gives _dmg percent of Cryo and Electro DMG and _stellar percent of Stellar-Conduct DMG against this opponent.
// Surging Bombardment: _hits=2, the same by Physical hits; Systematic Collapse: _physdmg percent of Physical DMG for a stack.
//
// theater_stormgale: an Electro Swirl gives the party a stack of Windblessing, each raises Swirl DMG by this many percent and Stellar Swirl
// DMG by _stellar, for _sec seconds, up to _stacks together with the other Windblessing, at most once in _wait frames. A new stack gives
// everybody _energy. Extreme Burst: _burst percent of Elemental Burst DMG for a stack; Extreme Thunderfall: _plunge of Plunging Attack DMG
// of the active character.
// theater_frostsquall: the same for Cryo Swirl and Stellar Swirl, with _cd percent of CRIT DMG for a stack. Extreme Icerime: a hit takes
// _res percent of Cryo and Anemo RES off for every stack, for _res_sec seconds.

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	theaterSuperconduct = "theater_superconduct"
	theaterStormgale    = "theater_stormgale"
	theaterFrostsquall  = "theater_frostsquall"
	theaterYielding     = "theater-yielding-"
	theaterColdrime     = "theater-coldrime-"
)

func isCryoOrElectro(e attributes.Element) bool {
	return e == attributes.Cryo || e == attributes.Electro
}

func addTheaterSuperconduct(c *core.Core, p map[string]int) {
	get := func(name string) int { return p[theaterSuperconduct+name] }
	percent := func(name string) float64 { return float64(get(name)) / 100 }
	type yielding struct{ stacks, next int }
	all := map[info.TargetKey]*yielding{}
	// of an opponent; the stacks end together with the RES they take
	of := func(t *enemy.Enemy) *yielding {
		y := all[t.Key()]
		if y == nil {
			y = &yielding{}
			all[t.Key()] = y
		}
		if y.stacks > 0 && !t.ResistModIsActive(theaterYielding+attributes.Cryo.String()) {
			y.stacks = 0
		}
		return y
	}
	dur, most := get("_sec")*theaterSecond, max(get("_stacks"), 1)
	res, phys := percent(""), percent("_phys")
	add := func(t *enemy.Enemy, y *yielding) {
		y.stacks = min(y.stacks+1, most)
		for _, x := range []struct {
			ele attributes.Element
			v   float64
		}{{attributes.Cryo, res}, {attributes.Electro, res}, {attributes.Physical, phys}} {
			t.AddResistMod(info.ResistMod{
				Base:  modifier.NewBaseWithHitlag(theaterYielding+x.ele.String(), dur),
				Ele:   x.ele,
				Value: -x.v * float64(y.stacks),
			})
		}
	}
	for _, e := range []event.Event{event.OnSuperconduct, event.OnStellarConduct} {
		c.Events.Subscribe(e, func(args ...any) {
			if t, ok := args[0].(*enemy.Enemy); ok {
				add(t, of(t))
			}
		}, theaterSuperconduct)
	}

	if hits, wait := get("_hits"), get("_wait"); hits > 0 {
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			t, ok := args[0].(*enemy.Enemy)
			if !ok {
				return
			}
			ele := args[1].(*info.AttackEvent).Info.Element
			if hits == 1 && !isCryoOrElectro(ele) || hits == 2 && ele != attributes.Physical {
				return
			}
			if y := of(t); y.stacks > 0 && c.F >= y.next {
				y.next = c.F + wait
				add(t, y)
			}
		}, theaterSuperconduct)
	}

	dmg, physDmg, stellar := percent("_dmg"), percent("_physdmg"), percent("_stellar")
	if dmg != 0 || physDmg != 0 {
		m := make([]float64, attributes.EndStatType)
		for _, char := range c.Player.Chars() {
			char.AddAttackMod(character.AttackMod{
				Base: modifier.NewBase(theaterSuperconduct+"-dmg", -1),
				Amount: func(a *info.AttackEvent, t info.Target) []float64 {
					e, ok := t.(*enemy.Enemy)
					if !ok {
						return nil
					}
					v := 0.0
					switch {
					case isCryoOrElectro(a.Info.Element):
						v = dmg
					case a.Info.Element == attributes.Physical:
						v = physDmg
					}
					m[attributes.DmgP] = v * float64(of(e).stacks)
					return m
				},
			})
		}
	}
	if stellar != 0 {
		// A reaction bonus does not know whom the hit lands on: this is heard right before the damage is counted.
		var target *enemy.Enemy
		c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
			target, _ = args[0].(*enemy.Enemy)
		}, theaterSuperconduct)
		for _, char := range c.Player.Chars() {
			char.AddReactBonusMod(character.ReactBonusMod{
				Base: modifier.NewBase(theaterSuperconduct+"-stellar", -1),
				Amount: func(ai info.AttackInfo) float64 {
					if target == nil || ai.AttackTag != attacks.AttackTagDirectStellarConduct {
						return 0
					}
					return stellar * float64(of(target).stacks)
				},
			})
		}
	}
}

// theaterWind is one of the Windblessings.
type theaterWind struct {
	stacks, until, next        int
	dur, wait                  int
	swirl, stellar, energy, cd float64
}

func (w *theaterWind) now(f int) float64 {
	if f >= w.until {
		w.stacks = 0
	}
	return float64(w.stacks)
}

func newTheaterWind(p map[string]int, name string) *theaterWind {
	get := func(s string) int { return p[name+s] }
	return &theaterWind{
		dur:     get("_sec") * theaterSecond,
		wait:    get("_wait"),
		swirl:   float64(get("")) / 100,
		stellar: float64(get("_stellar")) / 100,
		energy:  float64(get("_energy")),
		cd:      float64(get("_cd")) / 100,
	}
}

func addTheaterWind(c *core.Core, storm, frost map[string]int) {
	if storm == nil && frost == nil {
		return
	}
	electro, cryo := newTheaterWind(storm, theaterStormgale), newTheaterWind(frost, theaterFrostsquall)
	most := max(storm[theaterStormgale+"_stacks"], frost[theaterFrostsquall+"_stacks"], 1)
	// The Swirl that brings a stack is not raised by it yet: seen in a recorded fight.
	gain := func(w, other *theaterWind) func(...any) {
		return func(args ...any) {
			if _, ok := args[0].(*enemy.Enemy); !ok || c.F < w.next {
				return
			}
			w.next = c.F + w.wait
			c.Tasks.Add(func() {
				w.now(c.F)
				if w.stacks < most {
					w.stacks++
					if other.now(c.F); w.stacks+other.stacks > most {
						other.stacks--
					}
				}
				w.until = c.F + w.dur
				if w.energy > 0 {
					for _, char := range c.Player.Chars() {
						char.AddEnergy(theaterStormgale, w.energy)
					}
				}
			}, 1)
		}
	}
	if storm != nil {
		c.Events.Subscribe(event.OnSwirlElectro, gain(electro, cryo), theaterStormgale)
	}
	if frost != nil {
		on := gain(cryo, electro)
		c.Events.Subscribe(event.OnSwirlCryo, on, theaterFrostsquall)
		c.Events.Subscribe(event.OnStellarSwirl, on, theaterFrostsquall)
	}

	burst, plunge := float64(storm[theaterStormgale+"_burst"])/100, float64(storm[theaterStormgale+"_plunge"])/100
	for i, char := range c.Player.Chars() {
		char.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("theater-windblessing-swirl", -1),
			Amount: func(ai info.AttackInfo) float64 {
				switch ai.AttackTag {
				case attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro:
					return electro.now(c.F)*electro.swirl + cryo.now(c.F)*cryo.swirl
				case attacks.AttackTagReactionStellarSwirl, attacks.AttackTagDirectStellarSwirl:
					return electro.now(c.F)*electro.stellar + cryo.now(c.F)*cryo.stellar
				}
				return 0
			},
		})
		if cryo.cd > 0 {
			m := make([]float64, attributes.EndStatType)
			char.AddStatMod(character.StatMod{
				Base:         modifier.NewBase("theater-windblessing-cd", -1),
				AffectedStat: attributes.CD,
				Amount: func() []float64 {
					m[attributes.CD] = cryo.now(c.F) * cryo.cd
					return m
				},
			})
		}
		if burst > 0 || plunge > 0 {
			m := make([]float64, attributes.EndStatType)
			char.AddAttackMod(character.AttackMod{
				Base: modifier.NewBase("theater-windblessing-dmg", -1),
				Amount: func(a *info.AttackEvent, _ info.Target) []float64 {
					v := 0.0
					switch {
					case a.Info.AttackTag == attacks.AttackTagElementalBurst:
						v = burst
					case a.Info.AttackTag == attacks.AttackTagPlunge && c.Player.Active() == i:
						v = plunge
					}
					m[attributes.DmgP] = v * electro.now(c.F)
					return m
				},
			})
		}
	}

	if res := float64(frost[theaterFrostsquall+"_res"]) / 100; res > 0 {
		dur := frost[theaterFrostsquall+"_res_sec"] * theaterSecond
		c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
			t, ok := args[0].(*enemy.Enemy)
			n := cryo.now(c.F)
			if !ok || n == 0 {
				return
			}
			for _, e := range []attributes.Element{attributes.Cryo, attributes.Anemo} {
				t.AddResistMod(info.ResistMod{Base: modifier.NewBaseWithHitlag(theaterColdrime+e.String(), dur), Ele: e, Value: -res * n})
			}
		}, theaterFrostsquall)
	}
}
