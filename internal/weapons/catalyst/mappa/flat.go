package mappa

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MappaMare, newFlat, "0cb2059e93ca16f8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	stacks := flat.Keep(s, new(int))
	k, dmg := s.Key("mappa-mare"), 0.06+float64(c.Refine)*0.02
	give := common.FlatAllEle(s, "mappa-mare", 600, func() float64 { return dmg * float64(*stacks) })
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		give(c)
	}, flat.AnyReaction...)
	return nil
}
