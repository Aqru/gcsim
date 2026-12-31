package skyward

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkywardPride, newFlat, "3d6272f08730cd77") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, on, icd := float64(c.Refine), s.Key("skyward-pride-active"), s.Key("skyward-pride-icd")
	st := flat.Keep(s, &struct{ n int }{})
	c.AddStatMod(flat.StatMod{Key: s.Key("skyward pride"), Dur: -1, Stat: attributes.DmgP, Val: 0.06 + r*0.02})
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index {
			c.AddStatus(on, 1200, true)
			st.n = 0
		}
	})
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyward Pride Proc",
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       0.6 + r*0.2,
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Target(), nil, 0.1, 0.1)),
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
			return
		}
		if !c.StatusIsActive(on) || st.n >= 8 || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 18, true)
		st.n++
		s.QueueAttack(&ai, 0, 1)
	})
	return nil
}
