package flameforgedinsight

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FlameForgedInsight, newFlat, "a489c3144eaf88c0") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key(icdKey)
	m := flat.StatMod{Key: s.Key(buffKey), Dur: 15 * 60, Hitlag: true, Stat: attributes.EM, Val: 45 + r*15}
	common.FlatOnReact(s, c, func() {
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 15*60, true)
			c.AddEnergy(9 + r*3)
			c.AddStatMod(m)
		}
	}, flat.ElectroCharged, flat.Bloom, flat.CrystallizeHydro, flat.CrystallizePyro, flat.CrystallizeElectro, flat.CrystallizeCryo,
		flat.LunarCharged, flat.LunarBloom, flat.LunarCrystallize)
	return nil
}
