package character

import (
	"slices"
	"strconv"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type (
	// Status is basic mod for keeping track Status; usually affected by hitlag
	Status struct {
		modifier.Base
	}
	AttackMod struct {
		modifier.Base
		Amount func(atk *info.AttackEvent, t info.Target) []float64
	}
	CooldownMod struct {
		modifier.Base
		Amount func(a action.Action) float64
	}
	DamageReductionMod struct {
		modifier.Base
		Amount func() float64
	}
	HealBonusMod struct {
		modifier.Base
		Amount func() float64
	}
	ReactBonusMod struct {
		modifier.Base
		Amount func(info.AttackInfo) float64
	}
	StatMod struct {
		modifier.Base
		AffectedStat attributes.Stat
		Extra        bool
		Amount       func() []float64
	}
)

// Add.

func (c *CharWrapper) AddStatus(key string, dur int, hitlag bool) {
	mod := Status{
		Base: modifier.Base{
			ModKey: key,
			Dur:    dur,
			Hitlag: hitlag,
		},
	}
	if mod.Dur < 0 {
		mod.ModExpiry = -1
	} else {
		mod.ModExpiry = *c.f + mod.Dur
	}
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("status", c.Index(), &mod, c.log, overwrote, oldEvt)
}

// Add an AttackMod.
//
// Note: If the AttackMod can affect Lunar reaction damage, an additional subscription
// to OnSpecialReactionContrib should be added to apply the AttackMod to individual contributions
//
//	m := make([]float64, attributes.EndStatType)
//	m[attributes.CR] = 0.12
//	char.AddAttackMod(character.AttackMod{
//		Base: modifier.NewBaseWithHitlag("buff", 10*60),
//		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
//			if atk.Info.AttackTag != attacks.AttackTagElementalBurst {
//				return nil
//			}
//			return m
//		},
//	})
func (c *CharWrapper) AddAttackMod(mod AttackMod) {
	mod.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("attack", c.Index(), &mod, c.log, overwrote, oldEvt)
}

// Add a Cooldown Mod
//
//	char.AddCooldownMod(character.CooldownMod{
//		Base: modifier.NewBaseWithHitlag("buff", 10*60),
//		Amount: func(a action.Action) float64 {
//			switch a {
//			case action.ActionSkill,
//				action.ActionSpecialSkill:
//				return -0.15
//			}
//			return 0
//		},
//	})
func (c *CharWrapper) AddCooldownMod(mod CooldownMod) {
	mod.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("cd", c.Index(), &mod, c.log, overwrote, oldEvt)
}

func (c *CharWrapper) AddDamageReductionMod(mod DamageReductionMod) {
	mod.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("dr", c.Index(), &mod, c.log, overwrote, oldEvt)
}

// Add a HealBonusMod
//
//	char.AddHealBonusMod(character.HealBonusMod{
//		Base: modifier.NewBaseWithHitlag("buff", 18)60),
//		Amount: func() float64 {
//			return 0.3
//		},
//	})
func (c *CharWrapper) AddHealBonusMod(mod HealBonusMod) {
	mod.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("heal bonus", c.Index(), &mod, c.log, overwrote, oldEvt)
}

// Add a ReactBonusMod
//
//	char.AddReactBonusMod(character.ReactBonusMod{
//		Base: modifier.NewBaseWithHitlag("buff", 10*60),
//		Amount: func(ai info.AttackInfo) float64 {
//			switch ai.AttackTag {
//			case attacks.AttackTagOverloadDamage,
//				attacks.AttackTagBurningDamage:
//				return 0.5
//			}
//			return 0
//		},
//	})
func (c *CharWrapper) AddReactBonusMod(mod ReactBonusMod) {
	mod.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(&mod, *c.f)
	modifier.LogAdd("react bonus", c.Index(), &mod, c.log, overwrote, oldEvt)
}

// Add a StatMod
//
//	m := make([]float64, attributes.EndStatType)
//	m[attributes.EM] = 80
//	char.AddStatMod(character.StatMod{
//		 Base:		 modifier.NewBaseWithHitlag("buff", 10*60),
//		 AffectedStat: attributes.EM,
//		 Amount: func() []float64 {
//		 	return m
//		 },
//	})
func (c *CharWrapper) AddStatMod(mod StatMod) {
	// team buffs are refreshed hundreds of times per iteration, so the copies come from chunks
	if len(c.statMods) == 0 {
		c.statMods = make([]StatMod, 16)
	}
	m := &c.statMods[0]
	c.statMods = c.statMods[1:]
	*m = mod
	m.SetExpiry(*c.f)
	overwrote, oldEvt := c.mods.Add(m, *c.f)
	modifier.LogAdd("stat", c.Index(), m, c.log, overwrote, oldEvt)
}

// Delete.

func (c *CharWrapper) deleteMod(key string) {
	m := c.mods.Delete(key)
	if m != nil && (m.Expiry() > *c.f || m.Expiry() == -1) {
		m.Event().SetEnded(*c.f)
	}
}
func (c *CharWrapper) DeleteStatus(key string)             { c.deleteMod(key) }
func (c *CharWrapper) DeleteAttackMod(key string)          { c.deleteMod(key) }
func (c *CharWrapper) DeleteCooldownMod(key string)        { c.deleteMod(key) }
func (c *CharWrapper) DeleteDamageReductionMod(key string) { c.deleteMod(key) }
func (c *CharWrapper) DeleteHealBonusMod(key string)       { c.deleteMod(key) }
func (c *CharWrapper) DeleteReactBonusMod(key string)      { c.deleteMod(key) }
func (c *CharWrapper) DeleteStatMod(key string)            { c.deleteMod(key) }

// Active.

func (c *CharWrapper) modIsActive(key string) bool {
	_, ok := c.mods.FindCheckExpiry(key, *c.f)
	return ok
}
func (c *CharWrapper) StatusIsActive(key string) bool             { return c.modIsActive(key) }
func (c *CharWrapper) CooldownModIsActive(key string) bool        { return c.modIsActive(key) }
func (c *CharWrapper) DamageReductionModIsActive(key string) bool { return c.modIsActive(key) }
func (c *CharWrapper) HealBonusModIsActive(key string) bool       { return c.modIsActive(key) }
func (c *CharWrapper) ReactBonusModIsActive(key string) bool      { return c.modIsActive(key) }
func (c *CharWrapper) StatModIsActive(key string) bool            { return c.modIsActive(key) }

// Expiry.

func (c *CharWrapper) getModExpiry(key string) int {
	m := c.mods.Find(key)
	if m != -1 {
		return c.mods.Mods[m].Expiry()
	}
	// must be 0 if doesn't exist. avoid using -1 b/c that's infinite
	return 0
}
func (c *CharWrapper) StatusExpiry(key string) int { return c.getModExpiry(key) }

// Duration.

func (c *CharWrapper) getModDuration(key string) int {
	m := c.mods.Find(key)
	if m == -1 {
		return 0
	}
	if c.mods.Mods[m].Expiry() > *c.f {
		return c.mods.Mods[m].Expiry() - *c.f
	}
	return 0
}

func (c *CharWrapper) StatusDuration(key string) int { return c.getModDuration(key) }

// EachActiveMod calls fn with every active mod or status and its frames left, -1 if it has no end.
// Read only, for the decision trace.
func (c *CharWrapper) EachActiveMod(fn func(key string, dur int)) {
	for _, m := range c.mods.Mods {
		switch ex := m.Expiry(); {
		case ex == -1:
			fn(m.Key(), -1)
		case ex > *c.f:
			fn(m.Key(), ex-*c.f)
		}
	}
}

// Extend.

// extendMod returns true if mod is active and is extended
func (c *CharWrapper) extendMod(key string, ext int) bool {
	m, active := c.mods.FindCheckExpiry(key, *c.f)
	if m == -1 {
		return false
	}
	if !active {
		return false // nothing to extend is not active
	}
	// other wise add to expiry
	mod := c.mods.Mods[m]
	mod.Extend(mod.Key(), c.log, c.Index(), ext)
	return true
}

// If the status doesn't exist, adds it with the specified duration and hitlag.
// If the status exists and has lower duration, extends it to match the new duration.
// Otherwise does nothing
func (c *CharWrapper) RefreshOrAddStatus(key string, dur int, hitlag bool) {
	m := c.mods.Find(key)
	if m == -1 {
		c.AddStatus(key, dur, hitlag)
		return
	}

	if c.mods.Mods[m].Expiry() == -1 {
		// infinite duration, nothing to refresh
		return
	}

	if c.mods.Mods[m].Expiry()-*c.f < dur {
		mod := c.mods.Mods[m]
		ext := dur - (c.mods.Mods[m].Expiry() - *c.f)
		mod.Extend(mod.Key(), c.log, c.Index(), ext)
	}
}

func (c *CharWrapper) ExtendStatus(key string, ext int) bool { return c.extendMod(key, ext) }

// Amount.

// dropExpired removes the expired mods of type T. Call it after a loop over c.mods, not inside:
// Amount of a mod can read the stats of the same character or add a mod to it, so c.mods must
// stay whole until every Amount is done.
func dropExpired[T modifier.Mod](c *CharWrapper) {
	expired := func(v modifier.Mod) bool {
		_, ok := v.(T)
		return ok && v.Expiry() <= *c.f && v.Expiry() != -1
	}
	if slices.ContainsFunc(c.mods.Mods, expired) {
		c.mods.DropFunc(expired) // an outer loop can still walk the old slice
	}
}

func (c *CharWrapper) ApplyAttackMods(a *info.AttackEvent, t info.Target) []any {
	// skip if this is normal reaction damage
	// we still apply attack mods for direct lunar reaction damage
	if a.Info.AttackTag.IsReaction() && !a.Info.AttackTag.IsDirect() {
		return nil
	}

	var sb strings.Builder
	var logDetails []any

	if c.debug {
		logDetails = make([]any, 0, len(c.mods.Mods))
	}

	expired := false
	for _, v := range c.mods.Mods {
		m, ok := v.(*AttackMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}

		amt := m.Amount(a, t)
		reject := amt == nil
		addStats((*[attributes.EndStatType]float64)(&a.Snapshot.Stats), amt)

		if !c.debug {
			continue
		}
		modStatus := make([]string, 0, 2)
		sb.WriteString(m.Key())
		if !reject {
			modStatus = append(
				modStatus,
				"status: added",
				"expiry_frame: "+strconv.Itoa(m.Expiry()),
			)
			modStatus = append(
				modStatus,
				attributes.PrettyPrintStatsSlice(amt)...,
			)
		} else {
			modStatus = append(
				modStatus,
				"status: rejected",
				"reason: conditions not met",
			)
		}
		logDetails = append(logDetails, sb.String(), modStatus)
		sb.Reset()
	}
	if expired {
		dropExpired[*AttackMod](c)
	}
	return logDetails
}

func (c *CharWrapper) CDReduction(a action.Action, dur int) int {
	var cd float64 = 1
	expired := false
	for _, v := range c.mods.Mods {
		m, ok := v.(*CooldownMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}
		amt := m.Amount(a)
		c.log.NewEvent("applying cooldown modifier", glog.LogCooldownEvent, c.Index()).
			Write("key", m.Key()).
			Write("modifier", amt).
			Write("expiry", m.Expiry())
		cd += amt
	}
	if expired {
		dropExpired[*CooldownMod](c)
	}

	return int(float64(dur) * cd)
}

func (c *CharWrapper) DamageReduction(char int) float64 {
	expired := false
	amt := 0.0
	for _, v := range c.mods.Mods {
		m, ok := v.(*DamageReductionMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}
		amt += m.Amount()
	}
	if expired {
		dropExpired[*DamageReductionMod](c)
	}
	return amt
}

func (c *CharWrapper) HealBonus() float64 {
	expired := false
	amt := 0.0
	for _, v := range c.mods.Mods {
		m, ok := v.(*HealBonusMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}
		amt += m.Amount()
	}
	if expired {
		dropExpired[*HealBonusMod](c)
	}
	return amt
}

// TODO: consider merging this with just attack mods? reaction bonus should
// maybe just be it's own stat instead of being a separate mod really
func (c *CharWrapper) ReactBonus(atk info.AttackInfo) float64 {
	var evt glog.Event
	if c.debug {
		evt = c.log.NewEvent(atk.Abil+" [React Bonus]", glog.LogPreDamageMod, c.index)
	}
	expired := false
	amt := 0.0
	for _, v := range c.mods.Mods {
		m, ok := v.(*ReactBonusMod)
		if !ok {
			continue
		}
		if m.Expiry() <= *c.f && m.Expiry() != -1 {
			expired = true
			continue
		}
		val := m.Amount(atk)
		amt += val
		if c.debug && val != 0 {
			evt.Write(m.ModKey, val)
		}
	}
	if expired {
		dropExpired[*ReactBonusMod](c)
	}
	return amt
}
