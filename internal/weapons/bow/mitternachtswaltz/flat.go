package mitternachtswaltz

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MitternachtsWaltz, newFlat, "62b9e253e7a35397") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	val := .15 + .05*float64(c.Refine)
	give := func(key string, after, to func(*flat.Hit) bool) {
		k, bonus := s.Key("mitternachtswaltz-"+key), common.FlatAdd(attributes.DmgP, val, to)
		common.FlatOnDamage(s, c, after, func(*flat.Hit) { c.AddAttackMod(k, 300, true, bonus) })
	}
	give("ele", common.FlatIsNormal, common.FlatIsSkill)
	give("na", common.FlatIsSkill, common.FlatIsNormal)
	return nil
}
