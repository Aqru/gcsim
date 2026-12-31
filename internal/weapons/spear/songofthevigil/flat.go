package songofthevigil

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SongOfTheVigil, newFlat, "b118e15394af249c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	icd := s.Key(energyICDKey)
	m := flat.StatMod{Key: s.Key("song-of-the-vigil-atk"), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + r*0.05}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 9*60, true)
		c.AddEnergy(3 + r)
	}, flat.AnyReaction...)
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			c.AddStatMod(m)
		}
	}, flat.StellarConduct, flat.StellarSwirl)
	return nil
}
