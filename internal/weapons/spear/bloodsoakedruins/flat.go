package bloodsoakedruins

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BloodsoakedRuins, newFlat, "a4edafd1163817e6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	k, icd, bonus, energy := s.Key("bloodsoakedruins-lc"), s.Key(energyIcdKey), 0.24+r*0.12, 11+r
	charged := func(ai *flat.Info) float64 {
		if common.FlatLunarCharged(ai.AttackTag) {
			return bonus
		}
		return 0
	}
	common.FlatOnUse(s, c, action.ActionBurst, func() { c.AddReactBonusMod(k, 3.5*60, true, charged) })
	m := flat.StatMod{Key: s.Key("bloodsoakedruins-cd"), Dur: 6 * 60, Hitlag: true, Stat: attributes.CD, Val: 0.21 + r*0.07}
	s.OnReact(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index {
			return
		}
		c.AddStatMod(m)
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 14*60, true)
			c.AddEnergy(energy)
		}
	}, flat.LunarCharged)
	return nil
}
