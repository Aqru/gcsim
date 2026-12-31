package jean

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Jean, newFlat, "32da8bfda257baf6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 6
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		heal, dot, bonus float64
		snap             attributes.Stats
	}{})
	var (
		field    = s.PublicStatus("jean-q")
		baseICD  = s.Key(baseParticleICDKey)
		extraICD = s.Key(extraParticleICDKey)
		c2       = s.Key("jean-c2")
		c4       = s.Key("jean-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && k == "hold" && v >= 0:
			default:
				flat.Refuse("jean %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack
	var onA1 flat.CB
	if asc >= 1 {
		onA1 = func(h *flat.Hit) {
			if s.Rand.Float64() < 0.5 {
				s.Heal(c.Index, -1, h.Stats.TotalATK()*.15, c.Stat(attributes.Heal))
			}
		}
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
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
			At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: attackOffsets[n]}, attackRadius[n], attackFanAngles[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n], onA1)
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNormalAttack,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 1}, 1.8, 160)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Gale Blade",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 50,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 4, 4.1)),
	}
	base := func(*flat.Hit) {
		if c.StatusIsActive(baseICD) {
			return
		}
		c.AddStatus(baseICD, 0.3*60, true)
		s.QueueParticle(2, attributes.Anemo, c.ParticleDelay)
	}
	extra := func(*flat.Hit) {
		if c.StatusIsActive(extraICD) {
			return
		}
		c.AddStatus(extraICD, 1*60, true)
		if s.Rand.Float64() < 0.67 {
			s.QueueParticle(1, attributes.Anemo, c.ParticleDelay)
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		hold := min(p["hold"], 300)
		m := skillHitmark + hold
		c.Snapshot(&aiSkill, &st.snap)
		if cons >= 1 && p["hold"] >= 60 {
			st.snap[attributes.DmgP] += .4
		}
		s.QueueAttackWithSnap(&aiSkill, &st.snap, c.Base.Level, m, base, extra)
		c.SetCDWithDelay(action.ActionSkill, 360, m-2)
		a := flat.AbilAnim(skillFrames, skillFrames[action.ActionDash]+hold, action.SkillState)
		a.Frames, a.Fn = nil, func(next action.Action) int { return skillFrames[next] + hold }
		a.Length += hold
		return a
	}

	// burst
	area := combat.NewCircleHitOnTarget(s.Player(), nil, 6)
	near := s.Ref.Combat.EnemiesWithinArea(area, nil) != nil
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dandelion Breeze",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(area),
	}
	aiEnter := aiBurst
	aiEnter.Abil = "Dandelion Breeze (In/Out)"
	aiEnter.Mult = burstEnter[c.TalentBurst()]
	aiEnter.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6))
	heal := flat.Fn(func(int) { s.Heal(c.Index, -1, st.heal, st.bonus) })
	shred := flat.Fn(func(int) {
		if near {
			s.AddResistMod(c4, 72, attributes.Anemo, -0.4)
		}
	})
	tick := flat.Fn(func(int) {
		s.Heal(c.Index, s.Active(), st.dot, st.bonus)
		s.SwirlSelf(c.Index, 25)
		if cons >= 4 {
			shred(0)
		}
	})
	a4 := flat.Fn(func(int) {
		if asc >= 4 {
			c.AddEnergy(16)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.Snapshot(&aiBurst, &st.snap)
		s.QueueAttackWithSnap(&aiBurst, &st.snap, c.Base.Level, burstStart+15)
		s.StatusAdd(field, 600+burstStart)
		s.QueueAttackWithSnap(&aiEnter, &st.snap, c.Base.Level, burstStart)
		s.QueueAttackWithSnap(&aiEnter, &st.snap, c.Base.Level, 600+burstStart)
		atk := st.snap.TotalATK()
		st.bonus = st.snap[attributes.Heal]
		st.heal = burstInitialHealFlat[c.TalentBurst()] + atk*burstInitialHealPer[c.TalentBurst()]
		st.dot = burstDotHealFlat[c.TalentBurst()] + atk*burstDotHealPer[c.TalentBurst()]
		s.After(heal, 0, burstStart)
		if cons >= 4 {
			s.After(shred, 0, burstStart-1)
		}
		for i := 100; i <= 600+burstStart; i += 60 {
			s.After(tick, 0, i)
		}
		c.ConsumeEnergy(41)
		c.SetCDWithDelay(action.ActionBurst, 1200, 38)
		s.After(a4, 0, burstStart+1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 2 {
			s.OnParticle(func() {
				if s.Active() != c.Index {
					return
				}
				for _, x := range s.Chars {
					x.AddStatMod(flat.StatMod{Key: c2, Dur: 900, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.15})
				}
			})
		}
	}
}
