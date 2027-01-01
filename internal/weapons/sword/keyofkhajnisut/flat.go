package keyofkhajnisut

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KeyOfKhajNisut, newFlat, "388fb21ca41c47ff") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	em, emTeam := 0.0009+0.0003*r, 0.0015+0.0005*r
	c.AddStatMod(flat.StatMod{Key: s.Key("khaj-nisut"), Dur: -1, Stat: attributes.HPP, Val: 0.15 + 0.05*r})
	buff, team, icd, stacks := s.Key(buffKey), s.Key(teamBuffKey), s.Key(icdKey), flat.Keep(s, new(int))
	s.OnEnemyDamage(func(h *flat.Hit) {
		if s.Active() != c.Index || c.StatusIsActive(icd) || h.ActorIndex != c.Index ||
			h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		if !c.StatModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatMod(flat.StatMod{Key: buff, Dur: 1200, Hitlag: true, Stat: attributes.EM, Extra: true, Val: c.MaxHP() * em * float64(*stacks)})
		if *stacks == 3 {
			m := flat.StatMod{Key: team, Dur: 1200, Hitlag: true, Stat: attributes.EM, Extra: true, Val: c.MaxHP() * emTeam}
			for _, x := range s.Chars {
				x.AddStatMod(m)
			}
		}
		c.AddStatus(icd, 18, true)
	})
	return nil
}
