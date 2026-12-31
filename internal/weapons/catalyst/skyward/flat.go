package skyward

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkywardAtlas, newFlat, "134e5cad129cb3f3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("skyward-atlas-icd")
	st := flat.Keep(s, &struct{ snap attributes.Stats }{})
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyward Atlas Proc",
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       1.2 + r*0.4,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.2)),
	}
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 15), nil) != nil
	bird := flat.Fn(func(int) {
		if near {
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, 10)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal || c.StatusIsActive(icd) {
			return
		}
		if s.Rand.Float64() < 0.5 {
			return
		}
		c.Snapshot(&ai, &st.snap)
		for i := 1; i <= 6; i++ {
			s.After(bird, 0, i*147)
		}
		c.AddStatus(icd, 1800, true)
	})
	s.StatMods("skyward-atlas", -1, false, []attributes.Stat{
		attributes.PyroP, attributes.HydroP, attributes.CryoP, attributes.ElectroP, attributes.AnemoP, attributes.GeoP, attributes.DendroP,
	}, func(int) float64 { return 0.09 + r*0.03 })(c)
	return nil
}
