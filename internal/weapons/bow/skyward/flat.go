package skyward

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkywardHarp, newFlat, "8feaaa6e3d91473a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("skyward-harp-icd")
	c.AddStatMod(flat.StatMod{Key: s.Key("skyward harp"), Dur: -1, Stat: attributes.CD, Val: 0.15 + r*0.05})
	prob, cd := 0.5+0.1*r, 270-30*c.Refine
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyward Harp Proc",
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       1.25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)),
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		if s.Rand.Float64() > prob || h.Dmg == 0 {
			return
		}
		s.QueueAttack(&ai, 0, 1)
		c.AddStatus(icd, cd, true)
	})
	return nil
}
