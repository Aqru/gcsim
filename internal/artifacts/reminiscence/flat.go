package reminiscence

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ShimenawasReminiscence, newFlat, "e100060824f4eb7b") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("shim-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	icd, k := s.Key("shim-4pc-icd"), s.Key("shim-4pc")
	pay := flat.Fn(func(int) { c.AddEnergy(-15) })
	buff := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += 0.50
		}
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.Energy < 15 || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 600, true)
		s.After(pay, 0, 10)
		c.AddAttackMod(k, 600, true, buff)
	})
	return nil
}
