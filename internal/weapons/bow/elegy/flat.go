package elegy

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ElegyForTheEnd, newFlat, "10e4de0778d556c1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("elegy-em"), Dur: -1, Stat: attributes.EM, Val: 45 + r*15})
	unique := flat.StatMod{Key: s.Key("elegy-proc"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 75 + r*25}
	shared := flat.StatMod{Key: s.Key(common.MillennialKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: .15 + r*0.05}
	icd, cd, stacks := s.Key("elegy-sigil-icd"), s.Key("elegy-cd"), flat.Keep(s, new(int))
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
		default:
			return
		}
		if c.StatusIsActive(cd) || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 0.2*60, true)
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
