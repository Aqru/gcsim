package newbough

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.NewBough, newFlat, "d481031d1e6224d1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	normalATK, normalEM := 0.03+0.01*r, 15+5*r
	radianceATK, radianceDmg := 0.045+0.015*r, 0.06+0.02*r
	skill, icd, buff, stellar := s.Key(skillKey), s.Key(icdKey), s.Key(buffKey), s.Key(stellarKey)
	radiance := func() bool { return c.StatusIsActive(s.PolestarField()) || c.StatusIsActive(s.RadianceSwirl()) }
	stacks := flat.Keep(s, new(int))
	verdant := s.StatModsFn(buffKey, 6*60, true, []attributes.Stat{attributes.ATKP, attributes.EM}, func(i int) float64 {
		switch {
		case !radiance():
			return [...]float64{normalATK, normalEM}[i] * float64(*stacks)
		case i == 0:
			return radianceATK * float64(*stacks)
		}
		return 0
	})
	bonus := func(ai *flat.Info) float64 {
		if radiance() && ai.AttackTag.IsStellar() {
			return radianceDmg * float64(*stacks)
		}
		return 0
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			c.AddStatus(skill, 12*60, true)
		}
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || !c.StatusIsActive(skill) || c.StatusIsActive(icd) {
			return
		}
		if !c.StatModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		verdant(c)
		c.AddReactBonusMod(stellar, 6*60, true, bonus)
		c.AddStatus(icd, 60, true)
	})
	return nil
}
