package exaiphanesblade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

var travelers = map[keys.Char]bool{
	keys.AetherAnemo: true, keys.AetherGeo: true, keys.AetherElectro: true, keys.AetherDendro: true, keys.AetherHydro: true, keys.AetherPyro: true, keys.AetherCryo: true,
	keys.LumineAnemo: true, keys.LumineGeo: true, keys.LumineElectro: true, keys.LumineDendro: true, keys.LumineHydro: true, keys.LuminePyro: true, keys.LumineCryo: true,
}

func init() { flat.RegisterWeapon(keys.ExaiphanesBlade, newFlat, "7f8be8ff79693d9c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	ele := max(min(c.WeaponParamOr("elements", 7), 7), 1)
	if !travelers[c.Base.Key] {
		return nil
	}
	r := float64(c.Refine)
	icd, atk, energy := s.Key(onHitICDKey), 0.12+r*0.04, 3.0
	if c.Refine >= 3 {
		atk, energy = r*0.08, 5.0
	}
	m := flat.StatMod{Key: s.Key("exaiphanes-blade-atk"), Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: atk}
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 5*60, true)
		c.AddStatMod(m)
		c.AddEnergy(energy)
	})
	if c.Refine >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("exaiphanes-blade-cd"), Dur: -1, Stat: attributes.CD, Val: float64(ele) * 0.06})
	}
	return nil
}
