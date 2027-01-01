package athousandblazingsuns

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AThousandBlazingSuns, newFlat, "bb0becf853b5dd48") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct{ extended, src int }{})
	buff, crit, icd, extendICD := s.Key(BuffKey), s.Key(BuffKey+"-cd"), s.Key(BuffICDKey), s.Key(ExtendICDKey)
	mod := func(k flat.Key, stat attributes.Stat, v float64) flat.StatMod {
		return flat.StatMod{Key: k, Dur: BuffDur, Hitlag: true, Stat: stat, Fn: func() float64 {
			if c.Blessed() {
				return v * 1.75
			}
			return v
		}}
	}
	atk, cd := mod(buff, attributes.ATKP, 0.21+0.07*r), mod(crit, attributes.CD, 0.15+0.05*r)
	extend := func(n int) {
		c.ExtendStatMod(buff, n)
		c.ExtendStatMod(crit, n)
	}
	use := func() {
		if s.Active() == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, BuffICDDur, true)
			st.extended = 0
			c.AddStatMod(atk)
			c.AddStatMod(cd)
		}
	}
	s.OnUse(action.ActionSkill, use)
	s.OnUse(action.ActionBurst, use)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
			h.Element == attributes.Physical || h.Element == attributes.NoElement {
			return
		}
		if st.extended < 3 && c.StatModIsActive(buff) && !c.StatusIsActive(extendICD) {
			st.extended++
			c.AddStatus(extendICD, ExtendICDDur, true)
			extend(ExtendDur)
		}
	})
	var tick flat.Fn
	tick = func(src int) {
		if src != st.src {
			return
		}
		if c.Blessed() {
			if !c.StatModIsActive(buff) {
				return
			}
			extend(18)
		}
		s.After(tick, src, 18)
	}
	s.OnSwap(func(prev, next int) {
		if prev == c.Index && c.StatModIsActive(buff) {
			st.src = s.F
			tick(s.F)
		} else if next == c.Index {
			st.src = -1
		}
	})
	return nil
}
