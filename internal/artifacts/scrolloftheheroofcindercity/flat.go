package scrolloftheheroofcindercity

import (
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ScrollOfTheHeroOfCinderCity, newFlat, "348f957cf5181532") }

var flatReact = map[flat.React]info.ReactionType{
	flat.Overload:           info.ReactionTypeOverload,
	flat.Superconduct:       info.ReactionTypeSuperconduct,
	flat.StellarConduct:     info.ReactionTypeStellarConduct,
	flat.Melt:               info.ReactionTypeMelt,
	flat.Vaporize:           info.ReactionTypeVaporize,
	flat.Freeze:             info.ReactionTypeFreeze,
	flat.ElectroCharged:     info.ReactionTypeElectroCharged,
	flat.LunarCharged:       info.ReactionTypeLunarCharged,
	flat.LunarBloom:         info.ReactionTypeLunarBloom,
	flat.LunarCrystallize:   info.ReactionTypeLunarCrystallize,
	flat.SwirlHydro:         info.ReactionTypeSwirlHydro,
	flat.SwirlCryo:          info.ReactionTypeSwirlCryo,
	flat.StellarSwirl:       info.ReactionTypeStellarSwirl,
	flat.SwirlElectro:       info.ReactionTypeSwirlElectro,
	flat.SwirlPyro:          info.ReactionTypeSwirlPyro,
	flat.CrystallizeHydro:   info.ReactionTypeCrystallizeHydro,
	flat.CrystallizeCryo:    info.ReactionTypeCrystallizeCryo,
	flat.CrystallizeElectro: info.ReactionTypeCrystallizeElectro,
	flat.CrystallizePyro:    info.ReactionTypeCrystallizePyro,
	flat.Aggravate:          info.ReactionTypeAggravate,
	flat.Spread:             info.ReactionTypeSpread,
	flat.Quicken:            info.ReactionTypeQuicken,
	flat.Bloom:              info.ReactionTypeBloom,
	flat.Hyperbloom:         info.ReactionTypeHyperbloom,
	flat.Burgeon:            info.ReactionTypeBurgeon,
	flat.Burning:            info.ReactionTypeBurning,
}

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		s.OnNightsoulBurst(func(*flat.Hit) { c.AddEnergy(6) })
	}
	if count < 4 {
		return nil
	}
	mod := func(name string, dur int, val float64, ele attributes.Element) flat.StatMod {
		return flat.StatMod{Key: s.Key(fmt.Sprintf("%v-%v", name, ele)), Dur: dur, Hitlag: true, Stat: attributes.EleToDmgP(ele), Val: val}
	}
	for r, t := range flatReact {
		if !slices.Contains(reactToElements[t], c.Base.Element) {
			continue
		}
		var all, blessed []flat.StatMod
		for _, ele := range reactToElements[t] {
			all = append(all, mod("scroll-4pc", 15*60, 0.12, ele))
			blessed = append(blessed, mod("scroll-4pc-nightsoul", 20*60, 0.28, ele))
		}
		s.OnReact(func(h *flat.Hit) {
			if h.ActorIndex != c.Index {
				return
			}
			ns := c.Blessed()
			for _, x := range s.Chars {
				for i := range all {
					x.AddStatMod(all[i])
					if ns {
						x.AddStatMod(blessed[i])
					}
				}
			}
		}, r)
	}
	return nil
}
