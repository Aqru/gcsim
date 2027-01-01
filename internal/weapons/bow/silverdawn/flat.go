package silverdawn

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Silverdawn, newFlat, "1f27d2fb1cf8168f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	crit, energy := 0.28+r*0.12, 9.5+r*0.5
	atk := flat.StatMod{Key: s.Key(atkpKey), Dur: buffDur, Hitlag: true, Stat: attributes.ATKP, Val: 0.28 + r*0.12}
	cd, energyICD, extensionICD := s.Key(cdKey), s.Key(energyICDKey), s.Key(extensionICDKey)
	left := flat.Keep(s, new(int))
	direct := func(h *flat.Hit) {
		if h.AttackTag.IsStellarDirect() {
			h.Stats[attributes.CD] += crit
		}
	}
	use := func() {
		if s.Active() == c.Index {
			c.AddStatMod(atk)
			c.AddAttackMod(cd, buffDur, true, direct)
			*left = maxExtensions
		}
	}
	s.OnUse(action.ActionSkill, use)
	s.OnUse(action.ActionBurst, use)
	s.OnContribution(func(h *flat.Hit) {
		if h.AttackTag.IsStellarReact() && h.ActorIndex == c.Index && c.AttackModIsActive(cd) {
			h.Stats[attributes.CD] += crit
		}
	})
	stellar := func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		if !c.StatusIsActive(energyICD) {
			c.AddStatus(energyICD, 18*60, true)
			c.AddEnergy(energy)
		}
		if *left == 0 || !c.StatModIsActive(atk.Key) || c.StatusIsActive(extensionICD) {
			return
		}
		c.AddStatus(extensionICD, 0.1*60, true)
		c.ExtendStatMod(atk.Key, extension)
		c.ExtendAttackMod(cd, extension)
		*left--
	}
	s.OnReact(stellar, flat.StellarConduct, flat.StellarSwirl)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.AttackTag.IsStellar() {
			stellar(h)
		}
	})
	return nil
}
