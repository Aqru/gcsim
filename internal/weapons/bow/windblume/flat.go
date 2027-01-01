package windblume

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WindblumeOde, newFlat, "2eb8564128adc04d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("windblume"), Dur: 360, Hitlag: true, Stat: attributes.ATKP, Val: 0.12 + float64(c.Refine)*0.04}
	common.FlatOnUse(s, c, action.ActionSkill, func() { c.AddStatMod(m) })
	return nil
}
