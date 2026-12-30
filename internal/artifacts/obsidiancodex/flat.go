package obsidiancodex

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ObsidianCodex, newFlat, "696a121072783325") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddAttackMod(s.Key("obsidiancodex-2pc"), -1, false, func(h *flat.Hit) {
			if c.Blessed() && s.Active() == c.Index {
				h.Stats[attributes.DmgP] += 0.15
			}
		})
	}
	if count < 4 {
		return nil
	}
	icd := s.Key("obsidiancodex-4pc-icd")
	m := flat.StatMod{Key: s.Key("obsidiancodex-4pc"), Dur: 6 * 60, Hitlag: true, Stat: attributes.CR, Val: 0.4}
	spent := flat.Keep(s, new(float64))
	s.OnNightsoulConsume(func(char int, points float64) {
		if char != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		*spent += points
		if *spent >= 1 {
			*spent = 0
			c.AddStatus(icd, 60, true)
			c.AddStatMod(m)
		}
	})
	return nil
}
