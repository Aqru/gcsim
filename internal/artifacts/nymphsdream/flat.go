package nymphsdream

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.NymphsDream, newFlat, "f1db3643cde5aa94") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("nd-2pc"), Dur: -1, Stat: attributes.HydroP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	normal, charged, plunge, skill, burst := s.Key("nd-normal"), s.Key("nd-charged"), s.Key("nd-plunge"), s.Key("nd-skill"), s.Key("nd-burst")
	all := [...]flat.Key{normal, charged, plunge, skill, burst}
	stacks := func() int {
		n := 0
		for _, k := range all {
			if n < 3 && c.StatusIsActive(k) {
				n++
			}
		}
		return n
	}
	c.AddStatMod(flat.StatMod{Key: s.Key("nd-4pc"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
		n := stacks()
		if n == 0 {
			return 0
		}
		return 0.09*float64(n) - 0.02
	}})
	c.AddStatMod(flat.StatMod{Key: s.Key("nd-4pc-hydro"), Dur: -1, Stat: attributes.HydroP, Fn: func() float64 {
		n, v := stacks(), 0.0
		if n > 0 {
			v = 0.04
		}
		if n > 1 {
			v += 0.05
		}
		if n > 2 {
			v += 0.06
		}
		return v
	}})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			c.AddStatus(normal, 480, true)
		case attacks.AttackTagExtra:
			c.AddStatus(charged, 480, true)
		case attacks.AttackTagPlunge:
			c.AddStatus(plunge, 480, true)
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			c.AddStatus(skill, 480, true)
		case attacks.AttackTagElementalBurst:
			c.AddStatus(burst, 480, true)
		}
	})
	return nil
}
