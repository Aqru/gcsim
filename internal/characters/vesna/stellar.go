package vesna

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	stellarSwirlText = " (Stellar-Swirl)"
	stellarBonusKey  = "vesna-stellar-bonus"
)

func (c *char) hasRadiance() bool {
	return c.StatusIsActive(reactable.RadianceSwirlKey)
}

// toStellar turns ai into Stellar-Swirl DMG if Vesna has the radiance for it
func (c *char) toStellar(ai *info.AttackInfo, mult float64) {
	if !c.hasRadiance() {
		return
	}
	ai.Abil += stellarSwirlText
	ai.AttackTag = attacks.AttackTagDirectStellarSwirl
	ai.ICDTag = attacks.ICDTagNone
	ai.ICDGroup = attacks.ICDGroupDefault
	ai.Durability = 0
	ai.Mult = mult
	ai.IgnoreDefPercent = 1
}

func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarSwirlEnableKey] = 1

	hook := func(tag attacks.AttackTag) func(args ...any) {
		return func(args ...any) {
			atk := args[1].(*info.AttackEvent)
			if atk.Info.AttackTag != tag {
				return
			}

			bonus := min(c.TotalAtk()/100.0*0.007, 0.14)

			if c.Core.Flags.LogDebug {
				c.Core.Log.NewEvent("vesna adding stellar swirl base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
			}

			atk.Info.BaseDmgBonus += bonus
		}
	}

	c.Core.Events.Subscribe(event.OnEnemyHit, hook(attacks.AttackTagDirectStellarSwirl), stellarBonusKey)
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, hook(attacks.AttackTagReactionStellarSwirl), stellarBonusKey+"-reaction")
}
