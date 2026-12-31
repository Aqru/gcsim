package wine

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WineAndSong, newFlat, "7265886dceb8e967") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	until, less := flat.Keep(s, new(int)), .12+r*.02
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: s.Key("wineandsong"), Dur: 60 * 5, Hitlag: true, Stat: attributes.ATKP, Val: .15 + r*.05}, action.ActionDash)
	s.AddStamPercentMod(func(a action.Action) float64 {
		if a == action.ActionDash && *until > s.F && s.Active() == c.Index {
			return -less
		}
		return 0
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if s.Active() == c.Index && h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagNormal {
			*until = s.F + 300
		}
	})
	return nil
}
