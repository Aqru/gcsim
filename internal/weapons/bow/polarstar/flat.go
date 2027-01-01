package polarstar

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PolarStar, newFlat, "8ce38103327b444a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	dmg, stack, most := .09+r*.03, .075+r*.025, .06+r*.02
	normal, charged, skill, burst := s.Key("polar-star-normal"), s.Key("polar-star-charged"), s.Key("polar-star-skill"), s.Key("polar-star-burst")
	c.AddStatMod(flat.StatMod{Key: s.Key("polar-star-atk"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
		n := 0
		for _, k := range [...]flat.Key{normal, charged, skill, burst} {
			if c.StatusIsActive(k) {
				n++
			}
		}
		v := stack * float64(n)
		if n == 4 {
			v += most
		}
		return v
	}})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			c.AddStatus(normal, 720, true)
		case attacks.AttackTagExtra:
			c.AddStatus(charged, 720, true)
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			c.AddStatus(skill, 720, true)
		case attacks.AttackTagElementalBurst:
			c.AddStatus(burst, 720, true)
		}
	})
	c.AddAttackMod(s.Key("polar-star-dmg"), -1, false, func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
