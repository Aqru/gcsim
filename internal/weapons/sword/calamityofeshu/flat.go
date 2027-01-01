package calamityofeshu

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CalamityOfEshu, newFlat, "7637f5c6e8d0f145") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	dmg, cr := 0.15+0.05*r, 0.06+0.02*r
	c.AddAttackMod(s.Key("calamityofeshu"), -1, false, func(h *flat.Hit) {
		if (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && s.IsShielded(c.Index) {
			h.Stats[attributes.DmgP] += dmg
			h.Stats[attributes.CR] += cr
		}
	})
	return nil
}
