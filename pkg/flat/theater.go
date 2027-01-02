package flat

import (
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// pkg/simulation/theater_stacks.go: the blessings of the Theater that gather stacks.

const (
	superconductBlessing = "theater_superconduct"
	stormgaleBlessing    = "theater_stormgale"
	frostsquallBlessing  = "theater_frostsquall"
)

// stackParams are what the steps of these blessings bring, after the name of the reaction.
var stackParams = map[string][]string{
	superconductBlessing: {"", "_phys", "_sec", "_stacks", "_hits", "_wait", "_dmg", "_stellar", "_physdmg"},
	stormgaleBlessing:    {"", "_stellar", "_sec", "_stacks", "_wait", "_energy", "_burst", "_plunge"},
	frostsquallBlessing:  {"", "_stellar", "_sec", "_stacks", "_wait", "_cd", "_res", "_res_sec"},
}

func stackParam(k string) bool {
	for name, all := range stackParams {
		if rest, ok := strings.CutPrefix(k, name); ok {
			for _, x := range all {
				if x == rest {
					return true
				}
			}
		}
	}
	return false
}

func firstWith(profiles []info.CharacterProfile, name string) map[string]int {
	for i := range profiles {
		if p := profiles[i].Params; p[name] > 0 {
			return p
		}
	}
	return nil
}

func (s *Sim) stackBlessings(profiles []info.CharacterProfile) {
	if p := firstWith(profiles, superconductBlessing); p != nil {
		s.yielding(p)
	}
	s.windblessings(firstWith(profiles, stormgaleBlessing), firstWith(profiles, frostsquallBlessing))
}

func cryoOrElectro(e attributes.Element) bool { return e == attributes.Cryo || e == attributes.Electro }

func (s *Sim) yielding(p map[string]int) {
	get := func(name string) int { return p[superconductBlessing+name] }
	percent := func(name string) float64 { return float64(get(name)) / 100 }
	y := Keep(s, &struct{ stacks, next int }{})
	cryo, electro, physical := s.Key("theater-yielding-cryo"), s.Key("theater-yielding-electro"), s.Key("theater-yielding-physical")
	now := func() int {
		if y.stacks > 0 && !s.ResistModIsActive(cryo) {
			y.stacks = 0
		}
		return y.stacks
	}
	dur, most := get("_sec")*60, max(get("_stacks"), 1)
	res, phys := percent(""), percent("_phys")
	add := func() {
		y.stacks = min(y.stacks+1, most)
		n := float64(y.stacks)
		s.AddResistMod(cryo, dur, attributes.Cryo, -res*n)
		s.AddResistMod(electro, dur, attributes.Electro, -res*n)
		s.AddResistMod(physical, dur, attributes.Physical, -phys*n)
	}
	s.OnReact(func(*Hit) {
		now()
		add()
	}, Superconduct, StellarConduct)

	if hits, wait := get("_hits"), get("_wait"); hits > 0 {
		s.OnEnemyDamage(func(h *Hit) {
			if hits == 1 && !cryoOrElectro(h.Element) || hits == 2 && h.Element != attributes.Physical {
				return
			}
			if now() > 0 && s.F >= y.next {
				y.next = s.F + wait
				add()
			}
		})
	}

	dmg, physDmg, stellar := percent("_dmg"), percent("_physdmg"), percent("_stellar")
	if dmg != 0 || physDmg != 0 {
		key := s.Key("theater_superconduct-dmg")
		for _, c := range s.Chars {
			c.AddAttackMod(key, -1, false, func(h *Hit) {
				v := 0.0
				switch {
				case cryoOrElectro(h.Element):
					v = dmg
				case h.Element == attributes.Physical:
					v = physDmg
				}
				h.Stats[attributes.DmgP] += v * float64(now())
			})
		}
	}
	if stellar != 0 {
		key := s.Key("theater_superconduct-stellar")
		for _, c := range s.Chars {
			c.AddReactBonusMod(key, -1, false, func(ai *Info) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				return stellar * float64(now())
			})
		}
	}
}

// wind is one of the Windblessings: what it gives, and its stacks in the fight.
type wind struct {
	st                         *struct{ stacks, until, next int }
	dur, wait                  int
	swirl, stellar, energy, cd float64
}

func (w *wind) now(f int) float64 {
	if f >= w.st.until {
		w.st.stacks = 0
	}
	return float64(w.st.stacks)
}

func (s *Sim) wind(p map[string]int, name string) *wind {
	get := func(x string) int { return p[name+x] }
	return &wind{
		st:      Keep(s, &struct{ stacks, until, next int }{}),
		dur:     get("_sec") * 60,
		wait:    get("_wait"),
		swirl:   float64(get("")) / 100,
		stellar: float64(get("_stellar")) / 100,
		energy:  float64(get("_energy")),
		cd:      float64(get("_cd")) / 100,
	}
}

func (s *Sim) windblessings(storm, frost map[string]int) {
	if storm == nil && frost == nil {
		return
	}
	electro, cryo := s.wind(storm, stormgaleBlessing), s.wind(frost, frostsquallBlessing)
	most := max(storm[stormgaleBlessing+"_stacks"], frost[frostsquallBlessing+"_stacks"], 1)
	gain := func(w, other *wind) func(*Hit) {
		stack := Fn(func(int) {
			w.now(s.F)
			if w.st.stacks < most {
				w.st.stacks++
				if other.now(s.F); w.st.stacks+other.st.stacks > most {
					other.st.stacks--
				}
			}
			w.st.until = s.F + w.dur
			if w.energy > 0 {
				for _, c := range s.Chars {
					c.AddEnergy(w.energy)
				}
			}
		})
		return func(*Hit) {
			if s.F < w.st.next {
				return
			}
			w.st.next = s.F + w.wait
			s.After(stack, 0, 1)
		}
	}
	if storm != nil {
		s.OnReact(gain(electro, cryo), SwirlElectro)
	}
	if frost != nil {
		s.OnReact(gain(cryo, electro), SwirlCryo, StellarSwirl)
	}

	burst, plunge := float64(storm[stormgaleBlessing+"_burst"])/100, float64(storm[stormgaleBlessing+"_plunge"])/100
	swirlKey, cdKey, dmgKey := s.Key("theater-windblessing-swirl"), s.Key("theater-windblessing-cd"), s.Key("theater-windblessing-dmg")
	for i, c := range s.Chars {
		c.AddReactBonusMod(swirlKey, -1, false, func(ai *Info) float64 {
			switch ai.AttackTag {
			case attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro:
				return electro.now(s.F)*electro.swirl + cryo.now(s.F)*cryo.swirl
			case attacks.AttackTagReactionStellarSwirl, attacks.AttackTagDirectStellarSwirl:
				return electro.now(s.F)*electro.stellar + cryo.now(s.F)*cryo.stellar
			}
			return 0
		})
		if cryo.cd > 0 {
			c.AddStatMod(StatMod{Key: cdKey, Dur: -1, Stat: attributes.CD, Fn: func() float64 { return cryo.now(s.F) * cryo.cd }})
		}
		if burst > 0 || plunge > 0 {
			c.AddAttackMod(dmgKey, -1, false, func(h *Hit) {
				v := 0.0
				switch {
				case h.AttackTag == attacks.AttackTagElementalBurst:
					v = burst
				case h.AttackTag == attacks.AttackTagPlunge && s.active == i:
					v = plunge
				}
				h.Stats[attributes.DmgP] += v * electro.now(s.F)
			})
		}
	}

	if res := float64(frost[frostsquallBlessing+"_res"]) / 100; res > 0 {
		dur := frost[frostsquallBlessing+"_res_sec"] * 60
		rimeCryo, rimeAnemo := s.Key("theater-coldrime-cryo"), s.Key("theater-coldrime-anemo")
		s.OnEnemyDamage(func(*Hit) {
			if n := cryo.now(s.F); n > 0 {
				s.AddResistMod(rimeCryo, dur, attributes.Cryo, -res*n)
				s.AddResistMod(rimeAnemo, dur, attributes.Anemo, -res*n)
			}
		})
	}
}
