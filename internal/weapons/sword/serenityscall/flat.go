package serenityscall

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SerenitysCall, newFlat, "c5523805c3e653b1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	hp := 0.12 + 0.04*float64(c.Refine)
	if s.Moonsign() >= 2 {
		hp *= 2
	}
	m := flat.StatMod{Key: s.Key("serenityscall-hp"), Dur: 12 * 60, Hitlag: true, Stat: attributes.HPP, Val: hp}
	give := func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			c.AddStatMod(m)
		}
	}
	s.OnReact(give, flat.EnemyReaction...)
	s.OnReact(give, flat.Hyperbloom, flat.Burgeon)
	return nil
}
