package freminet

import (
	"fmt"
	"strings"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Freminet, newFlat, "bec85ea8fb6dc359") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ stacks, c4, c6 int }{})
	var (
		persTime  = s.Key(persTimeKey)
		stalking  = s.Key(burstKey)
		thrustICD = s.Key(particleICDKeyThrust)
		lv4ICD    = s.Key(particleICDKeyLv4)
		thornICD  = s.Key(skillAlignedICDKey)
		a4        = s.Key(a4Key)
		c4K       = s.Key(c4Key)
		c6K       = s.Key(c6Key)
		c46ICD    = s.Key(c4c6IcdKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("freminet %v[%v]", a, k)
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(persTime) }

	// detonation
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 2.5))
	aiThrust := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Pressurized Floe: Upward Thrust",
		AttackTag:        attacks.AttackTagElementalArt,
		ICDTag:           attacks.ICDTagElementalArt,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         75,
		Element:          attributes.Cryo,
		Durability:       25,
		Mult:             skillThrust[c.TalentSkill()],
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.08 * 60,
		At:               around,
	}
	var cryos, physicals [5]flat.Info // by stacks
	for n := range cryos {
		if n < 4 {
			ai := aiThrust
			ai.Abil = fmt.Sprintf("%v (Cryo Lvl %v)", pressureBaseName, n)
			ai.Mult, ai.HitlagHaltFrames, ai.PoiseDMG = skillPressureCryo[n][c.TalentSkill()], 0.10*60, 150
			if n > 0 {
				ai.PoiseDMG = 70
			}
			cryos[n] = ai
		}
		if n > 0 {
			ai := aiThrust
			ai.Abil = fmt.Sprintf("%v (Physical Lvl %v)", pressureBaseName, n)
			ai.ICDTag, ai.Element, ai.PoiseDMG = attacks.ICDTagNone, attributes.Physical, 70
			ai.Mult, ai.HitlagFactor, ai.HitlagHaltFrames = skillPressurePhys[n-1][c.TalentSkill()], 0, 0
			if n == 4 {
				ai.PoiseDMG, ai.HitlagFactor, ai.HitlagHaltFrames = 150, 0.01, 0.09*60
				ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{X: 0.5, Y: 0.5}, 3, 7))
			}
			physicals[n] = ai
		}
	}
	lv4 := func(*flat.Hit) {
		if !c.StatusIsActive(lv4ICD) {
			c.AddStatus(lv4ICD, 0.3*60, true)
			s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
		}
	}
	detonate := func() flat.Anim {
		i, n := 0, st.stacks
		var ball flat.CB
		if n == 4 {
			i, ball = 1, lv4
		}
		if n < 4 {
			s.QueueAttack(&cryos[n], 0, skillPressureHitmarks[i])
		}
		if n > 0 {
			s.QueueAttack(&physicals[n], 0, skillPressureHitmarks[i], ball)
		}
		if asc >= 1 && n != 4 {
			c.ReduceCD(action.ActionSkill, 60)
		}
		if cons >= 2 {
			if n == 4 {
				c.AddEnergy(3)
			} else {
				c.AddEnergy(2)
			}
		}
		c.DeleteStatus(persTime)
		st.stacks = 0
		return flat.AbilAnim(skillPressureFrames[i], skillPressureFrames[i][action.ActionJump], action.SkillState)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals, frosts [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           attackPoiseDMG[n],
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
		frosts[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Pressurized Floe: Pers Time Frost",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   25,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       skillAddNA[c.TalentSkill()],
			At:         normals[n].At,
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		if st.stacks >= 4 && c.StatusIsActive(persTime) {
			c.NormalCounter = 0
			return detonate()
		}
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m)
		if c.StatusIsActive(persTime) {
			ai, more := frosts[n], 1
			if c.StatusIsActive(stalking) {
				ai.Mult *= 2
				more = 2
			}
			s.QueueAttack(&ai, m+attackFrostDelay[n], m+attackFrostDelay[n])
			st.stacks = min(st.stacks+more, 4)
		}
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// skill
	aiThorn := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Pressurized Floe: Spiritbreath Thorn",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Mult:       skillBreath[c.TalentSkill()],
		At:         around,
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(thrustICD) {
			return
		}
		c.AddStatus(thrustICD, 0.3*60, true)
		n := 2.0
		if c.StatusIsActive(stalking) {
			n = 1
		}
		s.QueueParticle(n, attributes.Cryo, c.ParticleDelay)
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(persTime) {
			return detonate()
		}
		st.stacks = 0
		c.AddStatus(persTime, 10*60, true)
		s.QueueAttack(&aiThrust, 0, skillThrustHitmark, particle)
		if !c.StatusIsActive(thornICD) {
			c.AddStatus(thornICD, skillAlignedICD, true)
			s.QueueAttack(&aiThorn, 62, 62)
		}
		cd := 600
		if c.StatusIsActive(stalking) {
			cd = 3 * 60
		}
		c.SetCDWithDelay(action.ActionSkill, cd, 35)
		return flat.AbilAnim(skillThrustFrames, skillThrustFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Shadowhunter's Ambush",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.AddStatus(stalking, 10*60, true)
		c.ResetCD(action.ActionSkill)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, 60*15)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				c.DeleteStatus(stalking)
			}
		})
		pressure := func(stat attributes.Stat, v float64) func(h *flat.Hit) {
			return func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt && strings.HasPrefix(h.Abil, pressureBaseName) {
					h.Stats[stat] += v
				}
			}
		}
		if asc >= 4 {
			buff := pressure(attributes.DmgP, 0.4)
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == c.Index {
					c.AddAttackMod(a4, 5*60, true, buff)
				}
			}, flat.Shatter)
		}
		if cons >= 1 {
			c.AddAttackMod(s.Key(c1Key), -1, false, pressure(attributes.CR, 0.15))
		}
		if cons >= 4 {
			atk := flat.StatMod{Key: c4K, Dur: 6 * 60, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 { return float64(st.c4) * 0.09 }}
			cd := flat.StatMod{Key: c6K, Dur: 6 * 60, Hitlag: true, Stat: attributes.CD, Fn: func() float64 { return float64(st.c6) * 0.12 }}
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || c.StatusIsActive(c46ICD) {
					return
				}
				c.AddStatus(c46ICD, 18, true)
				if !c.StatModIsActive(c4K) {
					st.c4 = 0
				}
				st.c4 = min(st.c4+1, 2)
				c.AddStatMod(atk)
				if cons < 6 {
					return
				}
				if !c.StatModIsActive(c6K) {
					st.c6 = 0
				}
				st.c6 = min(st.c6+1, 3)
				c.AddStatMod(cd)
			}, flat.Shatter, flat.Freeze, flat.Superconduct, flat.StellarConduct)
		}
	}
}
