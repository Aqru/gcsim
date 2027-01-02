package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/effects"
)

// pkg/simulation/effects.go: the effects of pkg/effects.

// reactOf are the reactions of effects.Reactions, in their order.
var reactOf = [...]React{
	Overload, Superconduct, Melt, Vaporize, Freeze, ElectroCharged, Shatter,
	SwirlHydro, SwirlCryo, SwirlElectro, SwirlPyro,
	CrystallizeHydro, CrystallizeCryo, CrystallizeElectro, CrystallizePyro,
	Aggravate, Spread, Quicken, Bloom, Burning, LunarCharged, LunarBloom, LunarCrystallize, StellarConduct, StellarSwirl,
}

type effectHost struct {
	*Sim
	stacks []Key
	res    [][]Key
	blows  []Info
	run    Fn
}

func (s *Sim) effects(profiles []info.CharacterProfile) {
	all, err := effects.Of(profiles)
	if err != nil {
		Refuse("%v", err)
	}
	if len(all) == 0 {
		return
	}
	h := &effectHost{Sim: s}
	team := effects.NewTeam(all, h, len(s.Chars), 1)
	keepSlice(s, &team.State)
	h.run = team.Run
	at := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, effects.Radius))
	for n := range all {
		e, name := &all[n], effects.BlowName(n)
		h.stacks = append(h.stacks, s.Key(name))
		var res []Key
		for _, r := range e.Res {
			res = append(res, s.Key(name+" "+r.Element.String()))
		}
		h.res = append(h.res, res)
		h.blows = append(h.blows, Info{
			Abil:             name,
			AttackTag:        attacks.AttackTagNone,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          e.Element,
			IgnoreDefPercent: 1,
			SourceIsSim:      true,
			IsDeployable:     true,
			At:               at,
		})
		for i, c := range s.Chars {
			s.give(team, n, i, c)
		}
	}
	for r, x := range reactOf {
		s.OnReact(func(h *Hit) { team.React(r, h.ActorIndex, 0) }, x)
	}
	s.OnEnemyDamage(func(h *Hit) {
		if h.Dmg > 0 {
			team.Landed(effects.BlowOf(h.Abil), h.ActorIndex, 0, h.Element, h.AttackTag, h.Crit)
		}
	})
	s.OnHeal(func(h Healed) { team.Healed(h.Target, h.Amount) })
	s.OnSwap(func(_, next int) { team.Swapped(next) })
	s.OnExec(func(char int, a action.Action) {
		for i, x := range effects.Acts {
			if x.Action == a {
				team.Acted(i, char)
			}
		}
	})
	s.OnCore(team.CoreAppeared)
	s.OnHarmony(func(h *Hit) { team.InHarmony(h.ActorIndex, 0) })
	s.OnDebt(func(char int, change float64) {
		if change != 0 {
			team.InDebt(char)
		}
	})
}

func (s *Sim) give(team *effects.Team, n, i int, c *Char) {
	e, name := &team.Effects[n], effects.BlowName(n)
	if e.Dmg != 0 || e.CDmg != 0 {
		c.AddAttackMod(s.Key(name), -1, false, func(h *Hit) {
			dmg, cd := team.HitBonus(n, i, 0, h.Element, h.AttackTag)
			h.Stats[attributes.DmgP] += dmg
			h.Stats[attributes.CD] += cd
		})
	}
	if len(e.React) > 0 {
		c.AddReactBonusMod(s.Key(name), -1, false, func(ai *Info) float64 { return team.ReactBonus(n, i, ai.AttackTag, ai.AmpType) })
	}
	for k, x := range e.Stats {
		c.AddStatMod(StatMod{Key: s.Key(name + " " + x.Stat.String()), Dur: -1, Stat: x.Stat, Fn: func() float64 { return team.Stat(n, k, i) }})
	}
}

func (h *effectHost) Frame() int                            { return h.F }
func (h *effectHost) ElementOf(char int) attributes.Element { return h.Chars[char].Base.Element }
func (h *effectHost) Shielded(char int) bool                { return h.IsShielded(char) }
func (h *effectHost) Polestar(char int) bool                { return h.Chars[char].StatusIsActive(h.PolestarField()) }
func (h *effectHost) Quickened(int) bool                    { return h.AuraContains(attributes.Quicken) }
func (h *effectHost) Burning(int) bool                      { return h.IsBurning() }
func (h *effectHost) HasStacks(_, n int) bool               { return h.EnemyStatusIsActive(h.stacks[n]) }
func (h *effectHost) KeepStacks(_, n, dur int)              { h.EnemyStatus(h.stacks[n], dur, true) }

func (h *effectHost) TakeRes(_, n, i, dur int, ele attributes.Element, v float64) {
	h.AddResistMod(h.res[n][i], dur, ele, v)
}

func (h *effectHost) After(arg, delay int) { h.Sim.After(h.run, arg, delay) }

func (h *effectHost) AddEnergy(char int, v float64) {
	for i, c := range h.Chars {
		if char < 0 || char == i {
			c.AddEnergy(v)
		}
	}
}

func (h *effectHost) Heal(char int, part float64) {
	h.Sim.Heal(char, char, h.Chars[char].MaxHP()*part, 0)
}

func (h *effectHost) AddCore(char, _ int) { h.Sim.After(h.fnCore, char, coreDelay) }

func (h *effectHost) MaxEM() (em float64) {
	for _, c := range h.Chars {
		em = max(em, c.Stat(attributes.EM))
	}
	return em
}

func (h *effectHost) Blow(n, char, _ int, dmg float64, delay int) {
	ai := h.blows[n]
	ai.ActorIndex, ai.FlatDmg = char, dmg
	h.QueueAttackWithSnap(&ai, &attributes.Stats{}, 0, delay)
}
