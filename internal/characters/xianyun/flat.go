package xianyun

import (
	"fmt"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Xianyun, newFlat, "35a97b359c787fd4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 10, 10
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	s.Lifts()
	st := flat.Keep(s, &struct {
		leaps, src int
		free, hit  bool // the leap of c6; it has hit already
		boosts     [4]int
		atk        float64
		atkSrc     int
		stacks     int
		ratio      float64 // of the healing of c4
		c6         int
		wave       flat.Info // about to hit
		snap       attributes.Stats
	}{src: noSrcVal})
	var (
		leaping = s.Key(skillStateKey)
		partICD = s.Key(particleICDKey)
		q       = s.Key(burstKey)
		loss    = s.Key(lossKey)
		a1      = s.Key(a1Key)
		a4Open  = s.Key(a4WindowKey)
		a4ICD   = s.Key(a4ICDKey)
		c2      = s.Key(c2Key)
		c4ICD   = s.Key(c4Icd)
		c6      = s.Key(c6Key)
	)
	c.Fields = map[string]func() int{"adeptal-assistance": func() int { return st.stacks }}
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && st.leaps < 3 && (c.StatusIsActive(leaping) || c.StatusIsActive(c6))
	}
	c.Blocked = func(a action.Action) bool {
		return (a == action.ActionAttack || a == action.ActionCharge) && c.StatusIsActive(leaping)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if k != "travel" || v < 0 || a != action.ActionAttack && a != action.ActionCharge {
				flat.Refuse("xianyun %v[%v=%v]", a, k, v)
			}
		}
	}
	travel := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	healAll := func(amount float64) { s.Heal(c.Index, -1, amount, c.Stat(attributes.Heal)) }

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n]+travel(p))
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       charged[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3)),
	}
	afterNormal := func(next action.Action) int { return chargeFrames[next] - 14 }
	c.Charge = func(p flat.Params) flat.Anim {
		windup := 0
		a := flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
		if s.State() == action.NormalAttackState {
			windup = 14
			a.Frames, a.Fn, a.Length, a.CanQueue = nil, afterNormal, a.Length-14, a.CanQueue-14
		}
		s.QueueAttack(&aiCharge, chargeHitmark-windup, chargeHitmark-windup+travel(p))
		return a
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyladder",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Mult:       skillPress[c.TalentSkill()],
	}
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, skillRadius))
	c2Mod := flat.StatMod{Key: c2, Dur: c2Dur, Hitlag: true, Stat: attributes.ATKP, Val: 0.2}
	landed := flat.Fn(func(src int) {
		if st.src == src {
			c.ReduceCD(action.ActionSkill, 3*60)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(leaping) || st.leaps == 3 {
			st.leaps = 0
			st.free = c.StatusIsActive(c6)
			if st.free {
				st.c6--
				if st.c6 <= 0 {
					c.DeleteStatus(c6)
				}
			} else {
				c.SetCD(action.ActionSkill, 12*60)
			}
			st.hit = false
		}
		if cons >= 2 {
			c.AddStatMod(c2Mod)
		}
		if near && !st.hit {
			s.QueueAttack(&aiSkill, skillPressHitmark, skillPressHitmark)
			st.hit = true
		}
		n := st.leaps
		st.src = s.F
		c.QueueTask(landed, s.F, skillStateDur[n])
		c.AddStatus(leaping, skillStateDur[n], true)
		st.leaps++
		return flat.AbilAnim(skillLeapFrames[n], skillLeapFrames[n][action.ActionHighPlunge], action.SkillState)
	}

	// plunge
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, true)
			s.QueueParticle(particleCount, attributes.Anemo, c.ParticleDelay)
		}
	}
	var onA1, onC4 flat.CB
	if asc >= 1 {
		wane := flat.Fn(func(i int) { st.boosts[i]-- })
		onA1 = func(*flat.Hit) {
			for i, x := range s.Chars {
				st.boosts[i]++
				x.AddStatus(a1, a1Dur, true)
				x.QueueTask(wane, i, a1Dur)
			}
		}
	}
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if !c.StatusIsActive(c4ICD) {
				healAll(st.ratio * c.TotalAtk())
				c.AddStatus(c4ICD, c4IcdDur, true)
			}
		}
	}
	var waves [3]flat.Info
	for n := range waves {
		waves[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Driftcloud Wave (%v Leaps)", n+1),
			AttackTag:  attacks.AttackTagPlunge,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       leap[n][c.TalentSkill()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, plungeRadius[n])),
		}
	}
	wave := flat.Fn(func(n int) {
		st.wave = waves[n]
		c.Snapshot(&st.wave, &st.snap)
		if cons >= 6 {
			st.snap[attributes.CD] += c6Buff[st.leaps]
		}
		st.ratio = c4Ratio[st.leaps]
		var cb flat.CB
		if !st.free {
			cb = particle
		}
		s.QueueAttackWithSnap(&st.wave, &st.snap, c.Base.Level, 0, cb, onA1, onC4)
		c.DeleteStatus(leaping)
		st.leaps, st.hit, st.src = 0, false, noSrcVal
	})
	level := c.TalentAttack()
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFramesXY, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFramesXY[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFramesXY, Hitmark: highPlungeHitmark, CanQueue: highPlungeFramesXY[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})
	fall := func(usual func(flat.Params) flat.Anim) func(flat.Params) flat.Anim {
		return func(p flat.Params) flat.Anim {
			if !c.StatusIsActive(leaping) {
				return usual(p)
			}
			n := st.leaps - 1
			c.QueueTask(wave, n, plungeHitmarks[n])
			return flat.AbilAnim(driftcloudFrames[n], driftcloudFrames[n][action.ActionCharge], action.PlungeAttackState)
		}
	}
	c.LowPlunge, c.HighPlunge = fall(low), fall(high)

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Stars Gather at Dusk (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, burstRadius)),
	}
	aiStar := aiBurst
	aiStar.Abil, aiStar.ICDTag, aiStar.Mult = "Starwicker", attacks.ICDTagElementalBurst, burstDot[c.TalentBurst()]
	aiStar.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, burstDoTRadius))
	tick := flat.Fn(func(int) { healAll(healDotP[c.TalentBurst()]*c.TotalAtk() + healDotFlat[c.TalentBurst()]) })
	var watch flat.Fn
	watch = func(src int) {
		if st.atkSrc == src {
			st.atk = c.TotalAtk()
			s.After(watch, src, 0.5*60)
		}
	}
	start := flat.Fn(func(int) {
		s.QueueAttack(&aiBurst, 0, 0)
		healAll(healInstantP[c.TalentBurst()]*c.TotalAtk() + healInstantFlat[c.TalentBurst()])
		c.AddStatus(q, burstDuration, false)
		if cons >= 6 {
			c.AddStatus(c6, c6Dur, true)
			st.c6 = 8
		}
		s.Lift(burstDuration)
		st.stacks = 8
		for i := burstHeal; i <= burstHeal+burstDuration; i += 2.5 * 60 {
			s.After(tick, 0, i)
		}
		if asc >= 4 {
			st.atkSrc = s.F
			watch(s.F)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(18)
		c.QueueTask(start, 0, burstHitmark)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		for i, x := range s.Chars {
			x.AddAttackMod(s.Key("xianyun-a1-buff"), -1, false, func(h *flat.Hit) {
				if n := min(st.boosts[i], 4); n > 0 && h.AttackTag == attacks.AttackTagPlunge {
					h.Stats[attributes.CR] += a1Crit[n]
				}
			})
		}
		if asc >= 4 {
			most, ratio := 9000.0, 2.0
			if cons >= 2 {
				most, ratio = 18000, 4
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagPlunge || h.Durability == 0 || !c.StatusIsActive(a4Open) || c.StatusIsActive(a4ICD) {
					return
				}
				h.FlatDmg += min(most, ratio*st.atk)
				c.AddStatus(a4ICD, 0.4*60, true)
			})
		}
		s.OnApply(func(h *flat.Hit) {
			if h.ActorIndex != s.Active() || st.stacks <= 0 || h.Durability == 0 ||
				h.AttackTag != attacks.AttackTagPlunge && !strings.Contains(h.Abil, "Low Plunge") && !strings.Contains(h.Abil, "High Plunge") ||
				!s.ActiveChar().Lifted() || c.StatusIsActive(loss) {
				return
			}
			c.AddStatus(loss, lossIcd, false)
			s.QueueAttack(&aiStar, burstDoTDelay, burstDoTDelay)
			st.stacks--
			if st.stacks == 0 {
				s.Unlift()
			}
			c.AddStatus(a4Open, 1, false)
		})
	}
}
