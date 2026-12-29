package mitya

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	stellarBonusKey    = "mitya-stellar-bonus"
	stellarConductText = " (Stellar-Conduct)"
)

// stellarHit is direct Stellar-Conduct DMG scaling with EM, which doesn't need radiance
func (c *char) stellarHit(name string, mult float64, ap info.AttackPattern, delay int) {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             name + stellarConductText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		Element:          attributes.Electro,
		Mult:             mult,
		UseEM:            true,
		IgnoreDefPercent: 1,
	}
	c.Core.QueueAttack(ai, ap, delay, delay)
}

func (c *char) stellarInit() {
	c.Core.Flags.Custom[reactable.StellarConductEnableKey] = 1
	c.Core.Flags.Custom[reactable.PolestarFieldCarriedKey] = 1

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
			return
		}

		bonus := min(c.Stat(attributes.EM)*0.028e-2, 0.14)

		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("mitya adding stellar base damage", glog.LogCharacterEvent, c.Index()).Write("bonus", bonus)
		}

		atk.Info.BaseDmgBonus += bonus
	}, stellarBonusKey)
}
