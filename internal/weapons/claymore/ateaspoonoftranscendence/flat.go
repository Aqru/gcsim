package ateaspoonoftranscendence

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ATeaspoonOfTranscendence, newFlat, "a1efa0b7a63f2ede") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("a-teaspoon-of-transcendence-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.21 + 0.07*r})
	stacks, buff := flat.Keep(s, new(int)), 0.12+0.04*r
	icd, k := s.Key(stackGainICDKey), s.Key(stellarBuffKey)
	give := func(ai *flat.Info) float64 {
		if !ai.AttackTag.IsStellar() {
			return 0
		}
		return buff * float64(*stacks)
	}
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagExtra || c.StatusIsActive(icd) {
			return
		}
		if !c.ReactBonusModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatus(icd, 0.2*60, true)
		c.AddReactBonusMod(k, 5*60, true, give)
	})
	return nil
}
