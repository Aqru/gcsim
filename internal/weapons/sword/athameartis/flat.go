package athameartis

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AthameArtis, newFlat, "da62221a70b0647a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return func() {
		r := float64(c.Refine)
		cd, own, team, dur := 0.12+0.04*r, 0.15+0.05*r, 0.12+0.04*r, buffDur
		if s.Ref.Player.GetHexereiCount() >= 2 {
			own, team, dur = own*1.75, team*1.75, 2*60
		}
		c.AddAttackMod(s.Key("athame-burst-cd"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalBurst {
				h.Stats[attributes.CD] += cd
			}
		})
		self := flat.StatMod{Key: s.Key(bladeOfDaylightHoursBuff), Dur: buffDur, Stat: attributes.ATKP, Val: own}
		other := flat.StatMod{Key: s.Key(teamBuffKey), Dur: dur, Hitlag: true, Stat: attributes.ATKP, Val: team}
		give := func() {
			switch x := s.ActiveChar(); {
			case x == c:
			case x.StatModIsActive(other.Key): // of another holder too, with its refinement
				x.ExtendStatMod(other.Key, dur-x.ModDuration(other.Key))
			default:
				x.AddStatMod(other)
			}
		}
		src := flat.Keep(s, new(int))
		var refresh flat.Fn
		refresh = func(n int) {
			if *src == n && c.StatModIsActive(self.Key) {
				c.QueueTask(refresh, n, 60)
				give()
			}
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalBurst {
				return
			}
			on := c.StatModIsActive(self.Key)
			c.AddStatMod(self)
			if on {
				give()
				return
			}
			*src = s.F
			refresh(s.F)
		})
	}
}
