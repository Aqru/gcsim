package urakumisugiri

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.UrakuMisugiri, newFlat, "a89389013b691774") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	normal, skill, buff := 0.12+0.04*r, 0.18+0.06*r, s.Key(buffKey)
	twice := func(v float64) float64 {
		if c.StatusIsActive(buff) {
			return v * 2
		}
		return v
	}
	c.AddAttackMod(s.Key("urakumisugiri-na"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += twice(normal)
		}
	})
	c.AddAttackMod(s.Key("urakumisugiri-skill"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.DmgP] += twice(skill)
		}
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("urakumisugiri-def"), Dur: -1, Stat: attributes.DEFP, Val: 0.15 + 0.05*r})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.Element == attributes.Geo && h.ActorIndex == s.Active() {
			c.AddStatus(buff, 900, true)
		}
	})
	return nil
}
