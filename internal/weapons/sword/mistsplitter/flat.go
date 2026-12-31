package mistsplitter

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MistsplitterReforged, newFlat, "aac13c8db0ca1743") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	base, stack, most := 0.09+r*0.03, 0.06+r*0.02, 0.03+r*0.01
	normal, burst := s.Key(normalBuffKey), s.Key(burstBuffKey)
	own := attributes.EleToDmgP(c.Base.Element)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || h.Element == attributes.Physical {
			return
		}
		c.AddStatus(normal, 300, true)
	})
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index {
			c.AddStatus(burst, 600, true)
		}
	})
	for i := attributes.PyroP; i <= attributes.DendroP; i++ {
		m := flat.StatMod{Key: s.Key("mistsplitter#" + i.String()), Dur: -1, Stat: i, Val: base}
		if i == own {
			m.Fn = func() float64 {
				n := 0
				if c.Energy < c.EnergyMax || c.EnergyMax == 0 {
					n++
				}
				if c.StatusIsActive(normal) {
					n++
				}
				if c.StatusIsActive(burst) {
					n++
				}
				dmg := float64(n) * stack
				if n >= 3 {
					dmg += most
				}
				return base + dmg
			}
		}
		c.AddStatMod(m)
	}
	return nil
}
