package viridescent

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ViridescentVenerer, newFlat, "dbd5de3d6a95e340") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("vv-2pc"), Dur: -1, Stat: attributes.AnemoP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	c.AddReactBonusMod(s.Key("vv-4pc"), -1, false, func(ai *flat.Info) float64 {
		if ai.Amped || ai.Catalyzed {
			return 0
		}
		switch ai.AttackTag {
		case attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlPyro:
			return 0.6
		case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
			return 0.2
		}
		return 0
	})
	shred := func(ele attributes.Element, r ...flat.React) flat.Key {
		k := s.Key("vv" + ele.String())
		s.OnReact(func(h *flat.Hit) {
			if h.ActorIndex == c.Index && s.Active() == c.Index {
				s.AddResistMod(k, 10*60, ele, -0.4)
			}
		}, r...)
		return k
	}
	var ks [attributes.Physical + 1]flat.Key
	ks[attributes.Cryo] = shred(attributes.Cryo, flat.SwirlCryo, flat.StellarSwirl)
	ks[attributes.Electro] = shred(attributes.Electro, flat.SwirlElectro)
	ks[attributes.Hydro] = shred(attributes.Hydro, flat.SwirlHydro)
	ks[attributes.Pyro] = shred(attributes.Pyro, flat.SwirlPyro)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlPyro:
			s.AddResistMod(ks[h.Element], 10*60, h.Element, -0.4)
		}
	})
	return nil
}
