package sunnymorning

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SunnyMorningSleepIn, newFlat, "1f5b630c497e3ee2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	mult := 0.75 + 0.25*float64(c.Refine)
	swirl := flat.StatMod{Key: s.Key("sunny-morning-swirl"), Dur: 6 * 60, Hitlag: true, Stat: attributes.EM, Val: 120 * mult}
	skill := flat.StatMod{Key: s.Key("sunny-morning-skill"), Dur: 9 * 60, Hitlag: true, Stat: attributes.EM, Val: 96 * mult}
	burst := flat.StatMod{Key: s.Key("sunny-morning-burst"), Dur: 30 * 60, Stat: attributes.EM, Val: 32 * mult}
	last := -1
	flat.Keep(s, &last) // a double swirl counts once
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index && last != s.F {
			last = s.F
			c.AddStatMod(swirl)
		}
	}, flat.SwirlElectro, flat.SwirlCryo, flat.StellarSwirl, flat.SwirlHydro, flat.SwirlPyro)
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			c.AddStatMod(skill)
		case attacks.AttackTagElementalBurst:
			c.AddStatMod(burst)
		}
	})
	return nil
}
