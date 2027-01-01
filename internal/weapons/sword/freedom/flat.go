package freedom

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FreedomSworn, newFlat, "5a8b78bc68ee3d8a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := c.Refine
	c.AddStatMod(flat.StatMod{Key: s.Key("freedom-dmg"), Dur: -1, Stat: attributes.DmgP, Val: 0.075 + float64(r)*0.025})
	unique := .12 + 0.04*float64(r)
	shared := flat.StatMod{Key: s.Key(common.MillennialKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: .15 + float64(r)*0.05}
	mod := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += unique
		}
	}
	stacks := flat.Keep(s, new(int))
	icd, cd, key := s.Key("freedom-sworn-sigil-icd"), s.Key("freedom-sworn-cooldown"), s.Key("freedomsworn")
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(cd) || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 0.5*60, true)
		*stacks++
		if *stacks < 2 {
			return
		}
		*stacks = 0
		c.AddStatus(cd, 20*60, true)
		for _, x := range s.Chars {
			x.AddStatMod(shared)
			x.AddAttackMod(key, 12*60, true, mod)
		}
	}, flat.AnyReaction...)
	return nil
}
