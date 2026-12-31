package reliquary

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ReliquaryOfTruth, newFlat, "9cf417d7934a49a1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("reliquary-cr"), Dur: -1, Stat: attributes.CR, Val: 0.06 + 0.02*r})
	lies, truth := s.Key(secretOfLiesKey), s.Key(moonOfTruthKey)
	with := func(other flat.Key, val float64) func() float64 {
		return func() float64 {
			if c.StatModIsActive(other) {
				return val * 1.5
			}
			return val
		}
	}
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: lies, Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Fn: with(truth, 60+20*r)}, action.ActionSkill)
	cd := flat.StatMod{Key: truth, Dur: 4 * 60, Hitlag: true, Stat: attributes.CD, Fn: with(lies, 0.18+0.06*r)}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagDirectLunarBloom {
			c.AddStatMod(cd)
		}
	})
	return nil
}
