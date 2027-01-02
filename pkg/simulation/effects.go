package simulation

// The effects of pkg/effects in gcsim: what they are and how a config turns them on is told there.

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/effects"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const effectsKey = "season-effects"

type effectHost struct {
	c       *core.Core
	team    *effects.Team
	enemies []*enemy.Enemy
	react   *info.AttackEvent // of the reaction that is being told about
}

func setupEffects(c *core.Core, profiles []info.CharacterProfile) error {
	all, err := effects.Of(profiles)
	if err != nil || len(all) == 0 {
		return err
	}
	h := &effectHost{c: c}
	for _, t := range c.Combat.Enemies() {
		if e, ok := t.(*enemy.Enemy); ok {
			h.enemies = append(h.enemies, e)
		}
	}
	h.team = effects.NewTeam(all, h, len(profiles), len(h.enemies))
	h.subscribe()
	for n := range all {
		for i, char := range c.Player.Chars() {
			h.give(n, i, char)
		}
	}
	return nil
}

// index of an opponent: -1 for whatever is not one.
func (h *effectHost) index(t any) int {
	for i, e := range h.enemies {
		if x, ok := t.(*enemy.Enemy); ok && x == e {
			return i
		}
	}
	return -1
}

func (h *effectHost) subscribe() {
	on := h.c.Events.Subscribe
	for r, x := range effects.Reactions {
		on(x.Event, func(args ...any) {
			if t := h.index(args[0]); t >= 0 {
				h.react = args[1].(*info.AttackEvent)
				h.team.React(r, h.react.Info.ActorIndex, t)
			}
		}, effectsKey)
	}
	on(event.OnEnemyDamage, func(args ...any) {
		t, a := h.index(args[0]), args[1].(*info.AttackEvent)
		if t >= 0 && args[2].(float64) > 0 {
			h.team.Landed(effects.BlowOf(a.Info.Abil), a.Info.ActorIndex, t, a.Info.Element, a.Info.AttackTag, args[3].(bool))
		}
	}, effectsKey)
	on(event.OnHeal, func(args ...any) { h.team.Healed(args[1].(int), args[2].(float64)) }, effectsKey)
	on(event.OnCharacterSwap, func(args ...any) { h.team.Swapped(args[1].(int)) }, effectsKey)
	on(event.OnActionExec, func(args ...any) {
		for i, a := range effects.Acts {
			if a.Action == args[1].(action.Action) {
				h.team.Acted(i, args[0].(int))
			}
		}
	}, effectsKey)
	on(event.OnDendroCore, func(...any) { h.team.CoreAppeared() }, effectsKey)
	on(event.OnMoondriftHarmony, func(args ...any) {
		h.team.InHarmony(args[1].(*info.AttackEvent).Info.ActorIndex, max(h.index(args[0]), 0))
	}, effectsKey)
	on(event.OnHPDebt, func(args ...any) {
		if args[1].(float64) != 0 {
			h.team.InDebt(args[0].(int))
		}
	}, effectsKey)
}

func (h *effectHost) give(n, i int, char *character.CharWrapper) {
	e, name := &h.team.Effects[n], effects.BlowName(n)
	if e.Dmg != 0 || e.CDmg != 0 {
		m := make([]float64, attributes.EndStatType)
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(name+" dmg", -1),
			Amount: func(a *info.AttackEvent, t info.Target) []float64 {
				m[attributes.DmgP], m[attributes.CD] = h.team.HitBonus(n, i, max(h.index(t), 0), a.Info.Element, a.Info.AttackTag)
				return m
			},
		})
	}
	if len(e.React) > 0 {
		char.AddReactBonusMod(character.ReactBonusMod{
			Base:   modifier.NewBase(name+" react", -1),
			Amount: func(ai info.AttackInfo) float64 { return h.team.ReactBonus(n, i, ai.AttackTag, ai.AmpType) },
		})
	}
	for k, x := range e.Stats {
		m := make([]float64, attributes.EndStatType)
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(name+" stat "+x.Stat.String(), -1),
			AffectedStat: x.Stat,
			Amount: func() []float64 {
				m[x.Stat] = h.team.Stat(n, k, i)
				return m
			},
		})
	}
}

func (h *effectHost) Frame() int  { return h.c.F }
func (h *effectHost) Active() int { return h.c.Player.Active() }
func (h *effectHost) ElementOf(char int) attributes.Element {
	return h.c.Player.ByIndex(char).Base.Element
}

func (h *effectHost) Shielded(char int) bool {
	return h.c.Player.Shields.CharacterIsShielded(char, h.c.Player.Active())
}
func (h *effectHost) Polestar(char int) bool {
	return h.c.Player.Chars()[char].StatusIsActive(reactable.PolestarFieldKey)
}
func (h *effectHost) Quickened(t int) bool { return h.enemies[t].AuraContains(attributes.Quicken) }
func (h *effectHost) Burning(t int) bool   { return h.enemies[t].IsBurning() }

func (h *effectHost) HasStacks(t, n int) bool {
	return h.enemies[t].StatusIsActive(effects.BlowName(n))
}
func (h *effectHost) KeepStacks(t, n, dur int) {
	h.enemies[t].AddStatus(effects.BlowName(n), dur, true)
}

func (h *effectHost) TakeRes(t, n, _, dur int, ele attributes.Element, v float64) {
	h.enemies[t].AddResistMod(info.ResistMod{Base: modifier.NewBaseWithHitlag(effects.BlowName(n)+" "+ele.String(), dur), Ele: ele, Value: v})
}

func (h *effectHost) After(arg, delay int) { h.c.Tasks.Add(func() { h.team.Run(arg) }, delay) }

func (h *effectHost) AddEnergy(char int, v float64) {
	for i, x := range h.c.Player.Chars() {
		if char < 0 || char == i {
			x.AddEnergy(effectsKey, v)
		}
	}
}

func (h *effectHost) Heal(char int, part float64) {
	h.c.Player.Heal(info.HealInfo{Caller: char, Target: char, Message: effectsKey, Src: h.c.Player.ByIndex(char).MaxHP() * part})
}

func (h *effectHost) AddCore(_, t int) { h.enemies[t].AddBloomCore(h.react) }

func (h *effectHost) MaxEM() (em float64) {
	for _, x := range h.c.Player.Chars() {
		em = max(em, x.Stat(attributes.EM))
	}
	return em
}

func (h *effectHost) Blow(n, char, t int, dmg float64, delay int) {
	h.c.QueueAttackWithSnap(info.AttackInfo{
		ActorIndex:       char,
		Abil:             effects.BlowName(n),
		AttackTag:        attacks.AttackTagNone,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          h.team.Effects[n].Element,
		FlatDmg:          dmg,
		IgnoreDefPercent: 1, // nothing of the character, and no aura: only RES
		SourceIsSim:      true,
		IsDeployable:     true,
	}, info.Snapshot{}, combat.NewCircleHitOnTarget(h.enemies[max(t, 0)], nil, effects.Radius), delay)
}
