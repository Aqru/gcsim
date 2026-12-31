package lumidouceelegy

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LumidouceElegy, newFlat, "45fd122dd22abc9d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key(atkBuffKey), Dur: -1, Stat: attributes.ATKP, Val: 0.11 + 0.04*r})
	buff, icd, per, stacks := s.Key(bonusBuffKey), s.Key(energyICDKey), 0.05*r+0.13, flat.Keep(s, new(int))
	bonus := func(h *flat.Hit) { h.Stats[attributes.DmgP] += per * float64(*stacks) }
	gain := func() {
		if !c.AttackModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		if *stacks == 2 && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 12*60, true)
			c.AddEnergy(r + 11.0)
		}
		c.AddAttackMod(buff, 8*60, true, bonus)
	}
	common.FlatOnReact(s, c, gain, flat.Burning)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.Element == attributes.Dendro && s.IsBurning() {
			gain()
		}
	})
	return nil
}
