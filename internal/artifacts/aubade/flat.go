package aubade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.AubadeOfMorningstarAndMoon, newFlat, "28543ec4591df8ac") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count < 2 {
		return nil
	}
	return func() {
		c.AddStatMod(flat.StatMod{Key: s.Key("aubade-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
		if count < 4 {
			return
		}
		buff := 0.2
		if s.Moonsign() >= 2 {
			buff += 0.4
		}
		field := s.Key(aubade4pcOnFieldKey)
		s.OnSwap(func(prev, next int) {
			if prev == c.Index {
				c.DeleteStatus(field)
			} else if next == c.Index {
				c.AddStatus(field, 3*60, true)
			}
		})
		c.AddReactBonusMod(s.Key("aubade-4pc-dmg"), -1, false, func(ai *flat.Info) float64 {
			if !ai.AttackTag.IsLunar() || s.Active() == c.Index && !c.StatusIsActive(field) {
				return 0
			}
			return buff
		})
	}
}
