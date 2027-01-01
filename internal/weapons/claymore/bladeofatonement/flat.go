package bladeofatonement

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BladeOfAtonement, newFlat, "781020bd8d95c980") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	em := flat.StatMod{Key: s.Key("blade-of-atonement-em"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 48 + r*16}
	atk := flat.StatMod{Key: s.Key("blade-of-atonement-atk"), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.12 + r*0.04}
	common.FlatOnReact(s, c, func() { c.AddStatMod(em) }, flat.AnyReaction...)
	common.FlatOnReact(s, c, func() { c.AddStatMod(atk) }, flat.StellarConduct, flat.StellarSwirl)
	return nil
}
