package heartofdepth

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.HeartOfDepth, newFlat, "c1bc7ec333c7c850") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("hod-2pc"), Dur: -1, Stat: attributes.HydroP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	k := s.Key("hod-4pc")
	on := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += 0.30
		}
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			c.AddAttackMod(k, 900, true, on)
		}
	})
	return nil
}
