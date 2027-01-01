package peakpatrolsong

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PeakPatrolSong, newFlat, "d97c002e8636f591") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	def, dmg, teamDmg, most := 0.06+0.02*r, 0.075+0.025*r, 0.06+0.02*r, 0.192+0.064*r
	st := flat.Keep(s, &struct {
		stacks int
		team   float64
	}{})
	buff, icd := s.Key(buffKey), s.Key(icdKey)
	ele := []attributes.Stat{}
	for i := attributes.PyroP; i <= attributes.DendroP; i++ {
		ele = append(ele, i)
	}
	own := s.StatModsFn(buffKey, buffDur, true, append([]attributes.Stat{attributes.DEFP}, ele...), func(i int) float64 {
		if i == 0 {
			return def * float64(st.stacks)
		}
		return dmg * float64(st.stacks)
	})
	team := s.StatModsFn(teamBuffKey, teamBuffDur, true, ele, func(int) float64 { return st.team })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagPlunge || c.StatusIsActive(icd) {
			return
		}
		if !c.StatModIsActive(buff) {
			st.stacks = 0
		}
		st.stacks = min(st.stacks+1, 2)
		own(c)
		if st.stacks == 2 {
			total := c.NonExtraStat(attributes.BaseDEF)*(1+c.NonExtraStat(attributes.DEFP)) + c.NonExtraStat(attributes.DEF)
			st.team = min(teamDmg*total/1000.0, most)
			for _, x := range s.Chars {
				team(x)
			}
		}
		c.AddStatus(icd, icdDur, true)
	})
	return nil
}
