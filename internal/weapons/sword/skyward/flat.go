package skyward

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkywardBlade, newFlat, "eecc45b05166b7fd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, buff := float64(c.Refine), s.Key(buffKey)
	c.AddStatMod(flat.StatMod{Key: s.Key("skyward-blade-crit"), Dur: -1, Stat: attributes.CR, Val: 0.03 + r*0.01})
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: buff, Dur: 720, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.1}, action.ActionBurst)
	ai := common.FlatProc(s, c, "Skyward Blade Proc", .15+.05*r, 0)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && h.Dmg != 0 && c.StatModIsActive(buff) {
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
