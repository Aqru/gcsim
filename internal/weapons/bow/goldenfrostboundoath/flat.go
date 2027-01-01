package goldenfrostboundoath

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.GoldenFrostboundOath, newFlat, "419d33c44cf6c02b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key(defBuffKey), Dur: -1, Stat: attributes.DEFP, Val: 0.12 + 0.04*r})
	m := flat.StatMod{Key: s.Key(geoBuffKey), Dur: 6 * 60, Hitlag: true, Stat: attributes.GeoP, Val: 0.3 + 0.1*r}
	crystal := func(val float64) func(*flat.Info) float64 {
		return func(ai *flat.Info) float64 {
			if common.FlatLunarCrystallize(ai.AttackTag) {
				return val
			}
			return 0
		}
	}
	lcr, own, team := s.Key(lcrBuffKey), crystal(0.3+0.1*r), crystal(0.15+0.05*r)
	teamGeo := flat.StatMod{Key: s.Key(teamGeoBuffKey), Dur: 2 * 60, Hitlag: true, Stat: attributes.GeoP, Val: 0.15 + 0.05*r}
	teamLcr, src := s.Key(teamLcrBuffKey), flat.Keep(s, new(int))
	var tick flat.Fn
	tick = func(x int) {
		if *src != x || !c.StatModIsActive(m.Key) {
			return
		}
		c.QueueTask(tick, x, 60)
		if s.Moondrifts() == 0 {
			return
		}
		for _, y := range s.Chars {
			if y == c {
				continue
			}
			// a buff that is there keeps the value of its first giver
			if y.StatModIsActive(teamGeo.Key) {
				y.ExtendStatMod(teamGeo.Key, 2*60-y.ModDuration(teamGeo.Key))
			} else {
				y.AddStatMod(teamGeo)
			}
			if y.ReactBonusModIsActive(teamLcr) {
				y.ExtendReactBonusMod(teamLcr, 2*60-y.ModDuration(teamLcr))
			} else {
				y.AddReactBonusMod(teamLcr, 2*60, true, team)
			}
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagElementalArt || common.FlatLunarCrystallize(h.AttackTag)) {
			c.AddStatMod(m)
			c.AddReactBonusMod(lcr, 6*60, true, own)
			*src = s.F
			tick(s.F)
		}
	})
	return nil
}
