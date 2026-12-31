package skyward

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkywardSpine, newFlat, "71b58c2c6974b0bd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	s.StatMods("skyward spine", -1, false, []attributes.Stat{attributes.CR, attributes.AtkSpd}, func(i int) float64 {
		return [...]float64{0.06 + r*0.02, 0.12}[i]
	})(c)
	icd := s.Key("skyward-spine-icd")
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyward Spine Proc",
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       .25 + .15*r,
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Target(), nil, 0.1, 0.1)),
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || c.StatusIsActive(icd) {
			return
		}
		if s.Rand.Float64() > .5 {
			return
		}
		s.QueueAttack(&ai, 0, 1)
		c.AddStatus(icd, 120, true)
	})
	return nil
}
