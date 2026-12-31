package kingssquire

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KingsSquire, newFlat, "2e71800fc5cb34c1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, buff, icd := float64(c.Refine), s.Key("kingssquire"), s.Key("kingssquire-icd")
	m := flat.StatMod{Key: buff, Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 40 + r*20}
	ai := common.FlatProc(s, c, "King's Squire Proc", 0.8+r*0.2, 1.6)
	ai.Durability = 0
	hit := flat.Fn(func(int) {
		if c.StatModIsActive(buff) {
			c.DeleteStatMod(buff)
			s.QueueAttack(ai, 0, 1)
		}
	})
	use := func() {
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 20*60, true)
			c.AddStatMod(m)
			c.QueueTask(hit, 0, 12*60)
		}
	}
	common.FlatOnUse(s, c, action.ActionSkill, use)
	common.FlatOnUse(s, c, action.ActionBurst, use)
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index {
			hit(0)
		}
	})
	return nil
}
