package daybreakchronicles

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheDaybreakChronicles, newFlat, "8f460a70a722f749") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	per := 0.075 + float64(c.Refine)*0.025
	st := flat.Keep(s, &struct{ normal, skill, burst int }{maxStacks, maxStacks, maxStacks})
	of := func(t attacks.AttackTag) (*int, string) {
		switch t {
		case attacks.AttackTagNormal:
			return &st.normal, normalICDKey
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
			return &st.skill, skillICDKey
		case attacks.AttackTagElementalBurst:
			return &st.burst, burstICDKey
		}
		return nil, ""
	}
	c.AddAttackMod(s.Key("stirring-dawn-breeze"), -1, false, func(h *flat.Hit) {
		if n, _ := of(h.AttackTag); n != nil {
			h.Stats[attributes.DmgP] += per * float64(*n)
		}
	})
	icds := map[string]flat.Key{normalICDKey: s.Key(normalICDKey), skillICDKey: s.Key(skillICDKey), burstICDKey: s.Key(burstICDKey)}
	hex, rite := s.Key(hexICDKey), false
	s.OnEnemyHit(func(h *flat.Hit) {
		n, icd := of(h.AttackTag)
		if h.ActorIndex != c.Index || n == nil {
			return
		}
		k := icds[icd]
		if rite {
			k = hex
		}
		if c.StatusIsActive(k) {
			return
		}
		c.AddStatus(k, icdDur, true)
		if !rite {
			*n = min(*n+1, maxStacks)
			return
		}
		st.normal, st.skill, st.burst = min(st.normal+2, maxStacks), min(st.skill+2, maxStacks), min(st.burst+2, maxStacks)
	})
	var decay flat.Fn
	decay = func(int) {
		st.normal, st.skill, st.burst = max(st.normal-1, 0), max(st.skill-1, 0), max(st.burst-1, 0)
		c.QueueTask(decay, 0, 60)
	}
	c.QueueTask(decay, 0, 60)
	return func() { rite = s.Ref.Player.GetHexereiCount() >= 2 }
}
