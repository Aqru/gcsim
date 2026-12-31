package powersaw

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PortablePowerSaw, newFlat, "30c3df3d7c5aa501") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	em, refund := 30+10*float64(c.Refine), 1.5+0.5*float64(c.Refine)
	back := flat.Fn(func(n int) { c.AddEnergy(refund * float64(n)) })
	m := flat.StatMod{Key: s.Key(buffKey), Dur: buffDuration, Hitlag: true, Stat: attributes.EM}
	common.FlatSymbols(s, c, "portable-power-saw", func(n int) {
		x := m
		x.Val = em * float64(n)
		c.AddStatMod(x)
		c.QueueTask(back, n, 2*60)
	})
	return nil
}
