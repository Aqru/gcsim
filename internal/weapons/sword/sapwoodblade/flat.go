package sapwoodblade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SapwoodBlade, newFlat, "9acebb045820e472") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, pickup := s.Key(icdKey), c.WeaponParamOr("pickup_delay", 120) // 0: the leaf stays on the ground
	em := flat.StatMod{Key: s.Key(buffKey), Dur: 720, Hitlag: true, Stat: attributes.EM, Val: float64(45 + c.Refine*15)}
	leaf := flat.Fn(func(int) { s.ActiveChar().AddStatMod(em) })
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 1200, true)
		if pickup > 0 {
			s.After(leaf, 0, pickup)
		}
	}, flat.Burning, flat.Quicken, flat.Aggravate, flat.Spread, flat.Bloom, flat.LunarBloom, flat.Hyperbloom, flat.Burgeon)
	return nil
}
