package mailedflower

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MailedFlower, newFlat, "24671b266d3b5b04") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	val := [...]float64{0.09 + float64(c.Refine)*0.03, 36 + float64(c.Refine)*12}
	give := s.StatMods("mailedflower", 8*60, true, []attributes.Stat{attributes.ATKP, attributes.EM}, func(i int) float64 { return val[i] })
	common.FlatOnDamage(s, c, common.FlatIsSkill, func(*flat.Hit) { give(c) })
	common.FlatOnReact(s, c, func() {
		if s.Active() == c.Index {
			give(c)
		}
	}, flat.AnyReaction...)
	return nil
}
