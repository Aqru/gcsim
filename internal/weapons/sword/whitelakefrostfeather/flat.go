package whitelakefrostfeather

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WhitelakeFrostfeather, newFlat, "084f52513b1e3cf9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	var atk [3]flat.StatMod
	for i := range atk {
		atk[i] = flat.StatMod{Key: s.Key(fmt.Sprintf("whitelake-frostfeather-atk-%v", i+1)), Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.06 + 0.02*r}
	}
	crit, energy := 0.35+0.15*r, 3.5+0.5*r
	icd, stellar, energyICD := s.Key(stackGainICDKey), s.Key(stellarBuffKey), s.Key(energyICDKey)
	n := flat.Keep(s, new(int))
	s.OnEnemyHit(func(h *flat.Hit) {
		if c.StatusIsActive(icd) || h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		c.AddStatMod(atk[*n])
		c.AddStatus(icd, 0.1*60, true)
		*n = (*n + 1) % 3
		oldest := atk[*n].Key
		if !c.StatModIsActive(oldest) {
			return
		}
		c.AddAttackMod(stellar, c.ModDuration(oldest), true, func(h *flat.Hit) {
			if h.AttackTag.IsStellarDirect() {
				h.Stats[attributes.CD] += crit
			}
		})
	})
	refund := func(h *flat.Hit) {
		if h.ActorIndex == c.Index && c.AttackModIsActive(stellar) && !c.StatusIsActive(energyICD) {
			c.AddEnergy(energy)
			c.AddStatus(energyICD, 3.5*60, true)
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.AttackTag.IsStellar() {
			refund(h)
		}
	})
	s.OnReact(refund, flat.StellarConduct, flat.StellarSwirl)
	s.OnContribution(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && c.AttackModIsActive(stellar) && h.AttackTag.IsStellarReact() {
			h.Stats[attributes.CD] += crit
		}
	})
	return nil
}
