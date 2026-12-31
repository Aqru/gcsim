package verdict

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Verdict, newFlat, "6f416f6446b9742e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("verdict-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.15 + r*0.05})
	seal, window, per, stacks := s.Key(buffKey), s.Key(dmgWindowKey), 0.135+r*0.045, flat.Keep(s, new(int))
	gain := func() {
		if !c.StatusIsActive(seal) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		c.AddStatus(seal, buffDuration, true)
	}
	s.OnShielded(func(x *flat.Shield) {
		if x.Type == shield.Crystallize {
			gain()
		}
	})
	icd := s.Key(lcrSealGainICDKey)
	s.OnReact(func(*flat.Hit) {
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 60, true)
			gain()
		}
	}, flat.LunarCrystallize)
	spent := flat.Fn(func(int) {
		c.DeleteStatus(seal)
		*stacks = 0
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold || !c.StatusIsActive(seal) {
			return
		}
		if !c.StatusIsActive(window) {
			c.AddStatus(window, dmgWindowDuration, true)
			c.QueueTask(spent, 0, dmgWindowDuration)
		}
		h.Stats[attributes.DmgP] += per * float64(*stacks)
	})
	return nil
}
