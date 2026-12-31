package ultimateoverlordsmegamagicsword

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.UltimateOverlordsMegaMagicSword, newFlat, "da81f79d46a07fe6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	n, ok := c.Ref.Weapon.Params["melusines"]
	c.WeaponParam("melusines")
	if !ok {
		n = 6
	}
	more := max(float64(min(n, 6))/6, 0)
	c.AddStatMod(flat.StatMod{Key: s.Key("ultimateoverlordsmegamagicsword"), Dur: -1, Stat: attributes.ATKP, Val: (0.09 + float64(c.Refine)*0.03) * (1 + more)})
	return nil
}
