package flat

import (
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/effects"
)

// The params of a character that belong to the fight and not to the character: pkg/simulation/{reactbonus,abyss_shockwave,
// abyss_cards,abyss_swirl,theater_blessings,theater_stacks}.go, in the order simulation.New sets them up.

// Param is a param of the character line that the port knows. Whatever nobody has asked for refuses the team.
func (c *Char) Param(name string) (int, bool) {
	v, ok := c.params[name]
	delete(c.params, name)
	return v, ok
}

// Switch is a param that turns an upgrade off with 0; the upgrade is on without it.
func (c *Char) Switch(name string) bool {
	v, ok := c.Param(name)
	if ok && v != 0 && v != 1 {
		Refuse("%v %v=%v", c.Base.Key, name, v)
	}
	return !ok || v == 1
}

// startEnergy fills everybody up, or as far as start_energy says.
func (s *Sim) startEnergy(profiles []info.CharacterProfile) {
	for i, c := range s.Chars {
		c.Energy = c.EnergyMax
		if e, ok := profiles[i].Params["start_energy"]; ok {
			c.Energy = min(float64(e), c.EnergyMax)
		}
	}
}

// fightParams takes the params of the fight off all characters.
func (s *Sim) fightParams(profiles []info.CharacterProfile) {
	s.reactParams(profiles)
	for i := range profiles {
		if p := profiles[i].Params; p["abyss_shock"] > 0 {
			s.shockwave(p)
			break
		}
	}
	for i := range profiles {
		s.cards(s.Chars[i], profiles[i].Params)
	}
	for i := range profiles {
		if p := profiles[i].Params; p["abyss_swirl"] > 0 && p["abyss_swirl_dur"] > 0 {
			s.swirlBonus(float64(p["abyss_swirl"])/100, p["abyss_swirl_dur"])
			break
		}
	}
	s.blessings(profiles)
	s.effects(profiles)
	for _, c := range s.Chars {
		for k := range c.params {
			if !fightParam(k) {
				Refuse("parameter %v of %v", k, c.Base.Key)
			}
		}
	}
}

func fightParam(k string) bool {
	if g, ok := strings.CutPrefix(k, "react_"); ok {
		return reactGroups[g] != nil
	}
	if g, ok := strings.CutPrefix(k, "abyss_shock_on_"); ok {
		return g == "shielded" || reactGroups[g] != nil
	}
	if strings.HasPrefix(k, "theater_crystal_") {
		for _, x := range crystals {
			if g, ok := strings.CutPrefix(k, x.name); ok {
				return g == "" || g == "_sec" || g == "_pick" || g == "_lunar"
			}
		}
	}
	if stackParam(k) || effects.IsParam(k) {
		return true
	}
	switch k {
	case "start_energy", "abyss_shock", "abyss_shock_stacks", "abyss_shock_cd", "abyss_shock_gap", "abyss_dmg_normal", "abyss_dmg_skill", "abyss_dmg_burst",
		"abyss_cdr", "abyss_swirl", "abyss_swirl_dur", "theater_vaporize", "theater_vaporize_sec":
		return true
	}
	return false
}

func only(tags ...attacks.AttackTag) func(attacks.AttackTag) bool {
	return func(t attacks.AttackTag) bool {
		for _, x := range tags {
			if t == x {
				return true
			}
		}
		return false
	}
}

var reactGroups = map[string]func(attacks.AttackTag) bool{
	"superconduct":     only(attacks.AttackTagSuperconductDamage),
	"lunar":            attacks.AttackTag.IsLunar,
	"lunarcharged":     only(attacks.AttackTagReactionLunarCharge, attacks.AttackTagDirectLunarCharged),
	"lunarbloom":       only(attacks.AttackTagDirectLunarBloom),
	"lunarcrystallize": only(attacks.AttackTagReactionLunarCrystallize, attacks.AttackTagDirectLunarCrystallize),
	"stellar":          attacks.AttackTag.IsStellar,
	"stellarconduct":   only(attacks.AttackTagDirectStellarConduct),
	"stellarswirl":     only(attacks.AttackTagReactionStellarSwirl, attacks.AttackTagDirectStellarSwirl),
}

func (s *Sim) reactParams(profiles []info.CharacterProfile) {
	for i := range profiles {
		type bonus struct {
			match  func(attacks.AttackTag) bool
			amount float64
		}
		var all []bonus
		for k, v := range profiles[i].Params {
			if g, ok := strings.CutPrefix(k, "react_"); ok && v != 0 && reactGroups[g] != nil {
				all = append(all, bonus{reactGroups[g], float64(v) / 100})
			}
		}
		if len(all) == 0 {
			continue
		}
		s.Chars[i].AddReactBonusMod(s.Key("config-react-bonus"), -1, false, func(ai *Info) float64 {
			sum := 0.0
			for _, b := range all { // no tag is in more than two groups, so the order says nothing
				if b.match(ai.AttackTag) {
					sum += b.amount
				}
			}
			return sum
		})
	}
}

func (s *Sim) shockwave(params map[string]int) {
	onShielded := params["abyss_shock_on_shielded"] != 0
	var triggers []func(attacks.AttackTag) bool
	for k, v := range params {
		if g, ok := strings.CutPrefix(k, "abyss_shock_on_"); ok && v != 0 && reactGroups[g] != nil {
			triggers = append(triggers, reactGroups[g])
		}
	}
	need, gap, cd := max(params["abyss_shock_stacks"], 1), params["abyss_shock_gap"], params["abyss_shock_cd"]
	st := Keep(s, &struct{ stacks, nextStack, nextWave int }{})
	wave := Info{
		Abil:             "Abyss Blessing Shockwave",
		AttackTag:        attacks.AttackTagNone,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.NoElement,
		FlatDmg:          float64(params["abyss_shock"]),
		IgnoreDefPercent: 1,
		SourceIsSim:      true,
		IsDeployable:     true,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6)),
	}
	none := attributes.Stats{}
	s.OnEnemyDamage(func(h *Hit) {
		if h.Dmg <= 0 {
			return
		}
		hit := onShielded && h.ActorIndex == s.active && s.IsShielded(s.active)
		for _, m := range triggers {
			hit = hit || m(h.AttackTag)
		}
		if !hit {
			return
		}
		if s.F >= st.nextStack {
			st.stacks = min(st.stacks+1, need)
			st.nextStack = s.F + gap
		}
		if st.stacks < need || s.F < st.nextWave {
			return
		}
		st.stacks = 0
		st.nextWave = s.F + cd
		ai := wave
		ai.ActorIndex = h.ActorIndex
		s.QueueAttackWithSnap(&ai, &none, 0, 0)
	})
}

func (s *Sim) cards(c *Char, params map[string]int) {
	normal, skill, burst := float64(params["abyss_dmg_normal"])/100, float64(params["abyss_dmg_skill"])/100, float64(params["abyss_dmg_burst"])/100
	if normal != 0 || skill != 0 || burst != 0 {
		c.AddAttackMod(s.Key("abyss-card-dmg"), -1, false, func(h *Hit) {
			switch h.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				h.Stats[attributes.DmgP] += normal
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
				h.Stats[attributes.DmgP] += skill
			case attacks.AttackTagElementalBurst:
				h.Stats[attributes.DmgP] += burst
			}
		})
	}
	if v := params["abyss_cdr"]; v != 0 {
		less := -float64(v) / 100
		c.AddCooldownMod(s.Key("abyss-card-cdr"), -1, false, func(a action.Action) float64 {
			if a == action.ActionSkill || a == action.ActionBurst {
				return less
			}
			return 0
		})
	}
}

func (s *Sim) swirlBonus(bonus float64, dur int) {
	next := Keep(s, new(int))
	key, second := s.Key("abyss-swirl-dmg"), s.Key("abyss-swirl-dmg second element")
	on := func(h *Hit, stat attributes.Stat) {
		if h.ActorIndex != s.active || s.F < *next {
			return
		}
		*next = s.F + dur
		c := s.Chars[s.active]
		c.AddStatMod(StatMod{Key: key, Dur: dur, Stat: attributes.AnemoP, Val: bonus})
		c.AddStatMod(StatMod{Key: second, Dur: dur, Stat: stat, Val: bonus})
	}
	for r, stat := range map[React]attributes.Stat{SwirlPyro: attributes.PyroP, SwirlHydro: attributes.HydroP, SwirlCryo: attributes.CryoP, SwirlElectro: attributes.ElectroP} {
		s.OnReact(func(h *Hit) { on(h, stat) }, r)
	}
	s.OnReact(func(h *Hit) { on(h, eleStat[s.OtherSwirled()]) }, OtherSwirl)
}

var crystals = [...]struct {
	name  string
	stat  attributes.Stat
	react React
}{
	{"theater_crystal_pyro", attributes.PyroP, CrystallizePyro},
	{"theater_crystal_hydro", attributes.HydroP, CrystallizeHydro},
	{"theater_crystal_electro", attributes.ElectroP, CrystallizeElectro},
	{"theater_crystal_cryo", attributes.CryoP, CrystallizeCryo},
}

// lastWith gives the params of the last character with this one, or nil: its subscription takes the place of those before it.
func lastWith(profiles []info.CharacterProfile, name string) (p map[string]int) {
	for i := range profiles {
		if profiles[i].Params[name] > 0 {
			p = profiles[i].Params
		}
	}
	return p
}

func (s *Sim) blessings(profiles []info.CharacterProfile) {
	if params := lastWith(profiles, "theater_vaporize"); params != nil {
		v := params["theater_vaporize"]
		dur, less := params["theater_vaporize_sec"]*60, -float64(v)/100
		pyro, hydro := s.Key("theater-vaporize-pyro"), s.Key("theater-vaporize-hydro")
		s.OnReact(func(*Hit) {
			s.AddResistMod(pyro, dur, attributes.Pyro, less)
			s.AddResistMod(hydro, dur, attributes.Hydro, less)
		}, Vaporize)
	}
	for _, x := range crystals {
		params := lastWith(profiles, x.name)
		if params == nil {
			continue
		}
		pick := params[x.name+"_pick"] * 60
		mercy := s.crystalMercy(x.name, x.stat, params)
		waits := Keep(s, new(bool))
		collect := Fn(func(int) {
			*waits = false
			mercy()
		})
		s.OnReact(func(*Hit) {
			if *waits {
				return
			}
			*waits = true
			s.After(collect, 0, pick-s.F%max(pick, 1))
		}, x.react)
		for i := len(profiles) - 1; i >= 0; i-- { // the last one that says something of Lunar-Crystallize too
			if p := profiles[i].Params; p[x.name] > 0 && p[x.name+"_lunar"] > 0 {
				mercy := s.crystalMercy(x.name, x.stat, p)
				s.OnReact(func(*Hit) { mercy() }, LunarCrystallize)
				break
			}
		}
	}
	s.stackBlessings(profiles)
}

// crystalMercy is what a party gets for the shards of one element.
func (s *Sim) crystalMercy(name string, stat attributes.Stat, params map[string]int) func() {
	v, dur, lunar := float64(params[name])/100, params[name+"_sec"]*60, float64(params[name+"_lunar"])/100
	key, geo, moon := s.Key(name), s.Key(name+" geo"), s.Key(name+"-lunar")
	raise := func(ai *Info) float64 {
		if reactGroups["lunarcrystallize"](ai.AttackTag) {
			return lunar
		}
		return 0
	}
	return func() {
		for _, c := range s.Chars {
			c.AddStatMod(StatMod{Key: key, Dur: dur, Hitlag: true, Stat: stat, Val: v})
			c.AddStatMod(StatMod{Key: geo, Dur: dur, Hitlag: true, Stat: attributes.GeoP, Val: v})
			if lunar > 0 {
				c.AddReactBonusMod(moon, dur, true, raise)
			}
		}
	}
}
