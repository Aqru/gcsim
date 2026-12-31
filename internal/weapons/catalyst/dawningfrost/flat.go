package dawningfrost

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DawningFrost, newFlat, "bfea79518d9764f2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	charged := flat.StatMod{Key: s.Key("dawning-frost-ca"), Dur: 10 * 60, Hitlag: true, Stat: attributes.EM, Val: 54 + r*18}
	skill := flat.StatMod{Key: s.Key("dawning-frost-skill"), Dur: 10 * 60, Hitlag: true, Stat: attributes.EM, Val: 36 + r*12}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagExtra:
			c.AddStatMod(charged)
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			c.AddStatMod(skill)
		}
	})
	return nil
}
