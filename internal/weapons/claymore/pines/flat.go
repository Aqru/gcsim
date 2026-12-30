package pines

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SongOfBrokenPines, newFlat, "9a7ceafb6cc081f9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("pines-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.12 + r*0.04})
	speed := 0.09 + 0.03*r
	unique := flat.StatMod{Key: s.Key("pines-proc"), Dur: 12 * 60, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return speed
		}
		return 0
	}}
	shared := flat.StatMod{Key: s.Key(common.MillennialKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + 0.05*r}
	icd, cd, stacks := s.Key("songofbrokenpines-icd"), s.Key("songofbrokenpines-cooldown"), flat.Keep(s, new(int))
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
			return
		}
		if c.StatusIsActive(cd) || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 0.3*60, true)
		*stacks++
		if *stacks < 4 {
			return
		}
		*stacks = 0
		c.AddStatus(cd, 20*60, true)
		for _, x := range s.Chars {
			x.AddStatMod(unique)
			x.AddStatMod(shared)
		}
	})
	return nil
}
