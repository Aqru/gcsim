package beyondthechrysalis

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BeyondTheChrysalis, newFlat, "485410265cfb2008") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	stellar, icd, energy, bonus := s.Key(stellarBuffKey), s.Key(energyICDKey), 4.5+0.5*r, 0.27+0.09*r
	cd := flat.StatMod{Key: s.Key(cdKey), Dur: 10 * 60, Hitlag: true, Stat: attributes.CD, Val: 0.4 + 0.16*r}
	swirl := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagDirectStellarSwirl || ai.AttackTag == attacks.AttackTagReactionStellarSwirl {
			return bonus
		}
		return 0
	}
	n := flat.Keep(s, new(int))
	use := func() {
		if s.Active() != c.Index {
			return
		}
		switch *n {
		case 0:
			c.AddStatMod(cd)
		case 1:
			c.AddReactBonusMod(stellar, 10*60, true, swirl)
		case 2:
			if !c.StatusIsActive(icd) {
				c.AddEnergy(energy)
				c.AddStatus(icd, 4*60, true)
			}
		}
		*n = (*n + 1) % 3
	}
	s.OnUse(action.ActionSkill, use)
	s.OnUse(action.ActionBurst, use)
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index {
			*n = 0
			c.DeleteStatMod(cd.Key)
			c.DeleteReactBonusMod(stellar)
			c.DeleteStatus(icd)
		}
	})
	return nil
}
