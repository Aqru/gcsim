package fracturedhalo

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FracturedHalo, newFlat, "2bb405a4e0e6329c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	atk := flat.StatMod{Key: s.Key(AtkpBuff), Dur: 20 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.18 + r*0.06}
	lc, bonus := s.Key(LcBuff), 0.30+r*0.10
	use := func() {
		if s.Active() == c.Index {
			c.AddStatMod(atk)
		}
	}
	s.OnUse(action.ActionBurst, use)
	s.OnUse(action.ActionSkill, use)
	charged := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagDirectLunarCharged || ai.AttackTag == attacks.AttackTagReactionLunarCharge {
			return bonus
		}
		return 0
	}
	s.OnShielded(func(x *flat.Shield) {
		if x.Owner == c.Index && c.StatModIsActive(atk.Key) {
			for _, y := range s.Chars {
				y.AddReactBonusMod(lc, 20*60, true, charged)
			}
		}
	})
	return nil
}
