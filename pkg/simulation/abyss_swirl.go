package simulation

// The Spiral Abyss disorder of 7.3: "For 4s after the active character triggers a Swirl reaction, they gain a 75%
// bonus to the corresponding Elemental DMG based on the Elemental Types involved in the reaction. This effect
// cannot trigger again while active."
//
//	sucrose char lvl=90/90 cons=0 talent=9,9,9 +params=[abyss_swirl=75,abyss_swirl_dur=240];
//
// The effect belongs to the team, so the params go on any one character. abyss_swirl is the DMG bonus in percent,
// abyss_swirl_dur is in frames. Both the swirled element and Anemo are "involved". The bonus stays with the character
// who swirled, on and off the field, and the wait is one for the whole team. Stellar Swirl is another reaction and
// does not count.

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	abyssSwirlParam    = "abyss_swirl"
	abyssSwirlDurParam = "abyss_swirl_dur"
	abyssSwirlKey      = "abyss-swirl-dmg"
)

func setupAbyssSwirl(c *core.Core, profiles []info.CharacterProfile) {
	for _, p := range profiles {
		if p.Params[abyssSwirlParam] > 0 && p.Params[abyssSwirlDurParam] > 0 {
			addAbyssSwirl(c, float64(p.Params[abyssSwirlParam])/100, p.Params[abyssSwirlDurParam])
			return
		}
	}
}

func addAbyssSwirl(c *core.Core, bonus float64, dur int) {
	next := 0
	on := func(e event.Event, stat attributes.Stat, name string) {
		m := make([]float64, attributes.EndStatType)
		m[attributes.AnemoP] = bonus
		m[stat] = bonus
		c.Events.Subscribe(e, func(args ...any) {
			atk := args[1].(*info.AttackEvent)
			active := c.Player.Active()
			if atk.Info.ActorIndex != active || c.F < next {
				return
			}
			next = c.F + dur
			c.Player.Chars()[active].AddStatMod(character.StatMod{
				Base:         modifier.NewBase(abyssSwirlKey, dur),
				AffectedStat: attributes.NoStat,
				Amount:       func() []float64 { return m },
			})
		}, abyssSwirlKey+"-"+name)
	}
	on(event.OnSwirlPyro, attributes.PyroP, "pyro")
	on(event.OnSwirlHydro, attributes.HydroP, "hydro")
	on(event.OnSwirlCryo, attributes.CryoP, "cryo")
	on(event.OnSwirlElectro, attributes.ElectroP, "electro")
}
