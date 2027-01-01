package thunderingfury

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ThunderingFury, newFlat, "501fba14892be724") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("tf-2pc"), Dur: -1, Stat: attributes.ElectroP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	icd := s.Key("tf-4pc-icd")
	c.AddReactBonusMod(s.Key("tf-4pc"), -1, false, func(ai *flat.Info) float64 {
		if ai.Catalyzed && ai.Element == attributes.Electro {
			return 0.2
		}
		switch ai.AttackTag {
		case attacks.AttackTagOverloadDamage, attacks.AttackTagECDamage, attacks.AttackTagSuperconductDamage, attacks.AttackTagHyperbloom:
			return 0.4
		case attacks.AttackTagDirectLunarCharged, attacks.AttackTagReactionLunarCharge, attacks.AttackTagDirectStellarConduct:
			return 0.2
		}
		return 0
	})
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 48, true)
		c.ReduceCD(action.ActionSkill, 60)
	}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.Hyperbloom, flat.Quicken, flat.Aggravate)
	return nil
}
