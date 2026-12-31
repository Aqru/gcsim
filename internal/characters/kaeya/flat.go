package kaeya

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Kaeya, newFlat, "20ce3dd3ae91c9f1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 6
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src, c4 int
		snap    attributes.Stats
	}{})
	waltz, partICD := s.PublicStatus(burstKey), s.Key(particleICDKey)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("kaeya %v with parameters", a)
		}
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
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 || n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               auto[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: chargeOffsets[i]}, 2.2)),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump], action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Frostgnaw",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.2}, 4, 8)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		count := 2.0
		if s.Rand.Float64() < 0.67 {
			count = 3
		}
		s.QueueParticle(count, attributes.Cryo, c.ParticleDelay)
	}
	var a1, a4 flat.CB
	if asc >= 1 {
		a1 = func(h *flat.Hit) {
			s.Heal(c.Index, s.Active(), h.Stats.TotalATK()*.15, c.Stat(attributes.Heal))
		}
	}
	if asc >= 4 { // there is one enemy: the limit of two particles is out of reach
		a4 = func(*flat.Hit) {
			if s.AuraContains(attributes.Frozen) {
				s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
			}
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, 0, skillHitmark, a1, particle, a4)
		c.SetCDWithDelay(action.ActionSkill, 360, 25)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst; C2 needs an enemy that dies before the fight ends
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Glacial Waltz",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4)),
	}
	var icicle flat.Fn
	icicle = func(src int) {
		if s.StatusDuration(waltz) == 0 || st.src != src {
			return
		}
		s.QueueAttackWithSnap(&aiBurst, &st.snap, c.Base.Level, 0)
		s.After(icicle, src, 120)
	}
	count := 3
	if cons >= 6 {
		count++
	}
	c6 := flat.Fn(func(int) { c.AddEnergy(15) })
	c.Burst = func(flat.Params) flat.Anim {
		c.Snapshot(&aiBurst, &st.snap)
		s.StatusAdd(waltz, burstDuration+burstHitmark+1)
		st.src = s.F
		for i := range count {
			s.After(icicle, s.F, burstHitmark+120/count*i)
		}
		c.ConsumeEnergy(51)
		if cons >= 6 {
			s.After(c6, 0, 52)
		}
		c.SetCDWithDelay(action.ActionBurst, 900, burstCDStart)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	return func() {
		s.UtilityDash(c)
		if cons >= 1 {
			c.AddAttackMod(s.Key("kaeya-c1"), -1, false, func(h *flat.Hit) {
				if (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && s.AuraContains(attributes.Cryo, attributes.Frozen) {
					h.Stats[attributes.CR] += 0.15
				}
			})
		}
		if cons >= 4 {
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount <= 0 || s.F < st.c4 || c.HPRatio() >= 0.2 {
					return
				}
				st.c4 = s.F + 3600
				s.AddShield(flat.Shield{Type: shield.KaeyaC4, Owner: c.Index, Target: c.Index, Ele: attributes.Cryo, HP: .3 * c.MaxHP(), Expires: s.F + 1200})
			})
		}
	}
}
