package cranesechoingcall

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CranesEchoingCall, newFlat, "a6747924faae2f2f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	k, icd, dmg, energy := s.Key(buffKey), s.Key(energyIcdKey), 0.15+r*0.13, 2.25+r*0.25
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagPlunge {
			h.Stats[attributes.DmgP] += dmg
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.AttackTag != attacks.AttackTagPlunge {
			return
		}
		if h.ActorIndex == c.Index {
			for _, x := range s.Chars {
				x.AddAttackMod(k, buffDuration, true, buff)
			}
		}
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, energyIcd, true)
			c.AddEnergy(energy)
		}
	})
	return nil
}
