package prayer

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LostPrayerToTheSacredWinds, newFlat, "769a810a2edcf6b3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	per := 0.06 + float64(c.Refine)*0.02
	stacks := flat.Keep(s, new(int))
	*stacks = min(c.WeaponParam("stacks"), 4)
	var tick flat.Fn
	tick = func(int) {
		if s.Active() == c.Index && *stacks < 4 {
			*stacks++
		}
		c.QueueTask(tick, 0, 240)
	}
	c.QueueTask(tick, 0, 240)
	s.OnSwap(func(int, int) {
		if s.Active() != c.Index {
			*stacks = 0
		}
	})
	s.StatModsFn("lost-prayer", -1, false, []attributes.Stat{attributes.PyroP, attributes.HydroP, attributes.CryoP, attributes.ElectroP,
		attributes.AnemoP, attributes.GeoP, attributes.DendroP}, func(int) float64 { return per * float64(*stacks) })(c)
	return nil
}
