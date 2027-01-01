package lightbearingmoonshard

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LightbearingMoonshard, newFlat, "2ac33c34a9df5174") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.AddStatMod(flat.StatMod{Key: s.Key("lightbearing-moonshard-def"), Dur: -1, Stat: attributes.DEFP, Val: 0.15 + 0.05*float64(c.Refine)})
	k, bonus := s.Key(buffKey), 0.48+0.16*float64(c.Refine)
	crystal := func(ai *flat.Info) float64 {
		if common.FlatLunarCrystallize(ai.AttackTag) {
			return bonus
		}
		return 0
	}
	common.FlatOnUse(s, c, action.ActionSkill, func() { c.AddReactBonusMod(k, 5*60, true, crystal) })
	return nil
}
