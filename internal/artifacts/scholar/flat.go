package scholar

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Scholar, newFlat, "a4e248ebb7de76c9") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("scholar-2pc"), Dur: -1, Stat: attributes.ER, Val: 0.20})
	}
	if count < 4 {
		return nil
	}
	icd := s.Key("scholar-4pc-icd")
	s.OnParticle(func() {
		if s.Active() != c.Index {
			return
		}
		for _, x := range s.Chars {
			if x.StatusIsActive(icd) {
				continue
			}
			x.AddStatus(icd, 180, true)
			if x.Class == info.WeaponClassBow || x.Class == info.WeaponClassCatalyst {
				x.AddEnergy(3)
			}
		}
	})
	return nil
}
