package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

type radianceState int

const (
	radianceNone radianceState = iota
	radianceStellarConduct
	radianceStellarSwirl
)

const (
	stellarConductText = " (Stellar-Conduct)"
	stellarSwirlText   = " (Stellar-Swirl)"
)

const stellarBonusKey = "anastasya-stellar-bonus"

func (c *char) getRadiance() radianceState {
	if c.StatusIsActive(reactable.PolestarFieldKey) {
		return radianceStellarConduct
	}

	if c.StatusIsActive(reactable.RadianceSwirlKey) {
		return radianceStellarSwirl
	}

	return radianceNone
}

// toStellar turns ai into the DMG of the reaction Anastasya's radiance is for, if any
func (c *char) toStellar(ai *info.AttackInfo, sscMult, sswMult float64) {
	switch c.getRadiance() {
	case radianceStellarConduct:
		ai.Abil += stellarConductText
		ai.AttackTag = attacks.AttackTagDirectStellarConduct
		ai.Mult = sscMult
	case radianceStellarSwirl:
		ai.Abil += stellarSwirlText
		ai.AttackTag = attacks.AttackTagDirectStellarSwirl
		ai.Mult = sswMult
	default:
		return
	}
	ai.ICDTag = attacks.ICDTagNone
	ai.ICDGroup = attacks.ICDGroupDefault
	ai.Durability = 0
	ai.IgnoreDefPercent = 1
}

// toStellarWithDefault is for hits that are stellar in any case: without radiance they count as
// Stellar-Conduct
func (c *char) toStellarWithDefault(ai *info.AttackInfo, sscMult, sswMult float64) {
	if c.getRadiance() != radianceNone {
		c.toStellar(ai, sscMult, sswMult)
		return
	}
	ai.Abil += stellarConductText
	ai.AttackTag = attacks.AttackTagDirectStellarConduct
	ai.ICDTag = attacks.ICDTagNone
	ai.ICDGroup = attacks.ICDGroupDefault
	ai.Durability = 0
	ai.Mult = sscMult
	ai.IgnoreDefPercent = 1
}

func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		if !atk.Info.AttackTag.IsStellarDirect() {
			return
		}

		bonus := min(c.TotalAtk()/100.0*0.007, 0.14)

		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("anastasya adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}

		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey)

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}

		bonus := min(c.TotalAtk()/100.0*0.007, 0.14)

		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("anastasya adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}

		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey+"-reaction")
}
