package cashflow

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CashflowSupervision, newFlat, "96b59a845b6ae458") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("cashflow-supervision-atkp"), Dur: -1, Stat: attributes.ATKP, Val: 0.12 + 0.04*r})
	buff, icd, stellar, stacks := s.Key(buffKey), s.Key(buffIcd), s.Key(stellarKey), flat.Keep(s, new(int))
	normal, charged := 0.12+0.04*r, 0.105+0.035*r
	dmg := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			h.Stats[attributes.DmgP] += normal * float64(*stacks)
		case attacks.AttackTagExtra:
			h.Stats[attributes.DmgP] += charged * float64(*stacks)
		}
	}
	react := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagDirectStellarConduct {
			return charged * float64(*stacks)
		}
		return 0
	}
	speed := 0.06 + r*0.02
	spd := flat.StatMod{Key: s.Key(atkSpdKey), Dur: 4 * 60, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return speed
		}
		return 0
	}}
	changed := func() {
		if c.StatusIsActive(icd) {
			return
		}
		if !c.AttackModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatus(icd, 0.3*60, true)
		c.AddAttackMod(buff, 4*60, true, dmg)
		c.AddReactBonusMod(stellar, 4*60, true, react)
		if *stacks == 3 {
			c.AddStatMod(spd)
		}
	}
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char == c.Index && s.Active() == c.Index && d.Amount > 0 {
			changed()
		}
	})
	s.OnHeal(func(h flat.Healed) {
		if s.Active() == c.Index && h.Target == c.Index && h.Amount > 0 && math.Abs(h.Amount-h.Over) > 1e-9 {
			changed()
		}
	})
	return nil
}
