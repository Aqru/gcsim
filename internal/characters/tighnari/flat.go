package tighnari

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

func init() { flat.RegisterChar(keys.Tighnari, newFlat, "20999d101db5c044") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		arrows int
		snap   attributes.Stats
	}{})
	var (
		suffusion = s.Key(vijnanasuffusionStatus)
		partICD   = s.Key(particleICDKey)
		a1        = s.Key("tighnari-a1")
		a4        = s.Key("tighnari-a4")
		c1        = s.Key("tighnari-c1")
		c2        = s.Key("tighnari-c2")
		c4        = s.Key("tighnari-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim || a == action.ActionSkill || a == action.ActionBurst):
			case a == action.ActionAim && (k == "weakspot" || k == "wreath" || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv2):
			default:
				flat.Refuse("tighnari %v[%v=%v]", a, k, v)
			}
		}
	}
	param := func(p flat.Params, k string, usual int) int {
		if v, ok := p[k]; ok {
			return v
		}
		return usual
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	small := combat.NewCircleHit(s.Player(), s.Target(), nil, 1)
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         box,
			})
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		travel := param(p, "travel", 10)
		for i, m := range attackHitmarks[n] {
			s.QueueAttack(&normals[n][i], m, m+travel)
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}

	// aim
	var aims [3]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Dendro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0], aims[2] = aims[1], aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	aims[2].Abil = "Fully-Charged Aimed Shot (Wreath Arrow)"
	aims[2].Mult = wreath[c.TalentAttack()]
	aiBloom := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Clusterbloom Arrow",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupTighnari,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       clusterbloom[c.TalentAttack()],
		At:         s.Pattern(small),
	}
	aiKarma := aiBloom
	aiKarma.Abil = "Karma Adjudged From the Leaden Fruit"
	aiKarma.ICDTag = attacks.ICDTagNone
	aiKarma.ICDGroup = attacks.ICDGroupDefault
	aiKarma.Mult = 1.5
	bloom := flat.Fn(func(travel int) {
		ai := aiBloom
		c.Snapshot(&ai, &st.snap)
		for range 4 {
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, travel)
		}
		if cons >= 6 {
			s.QueueAttackWithSnap(&aiKarma, &st.snap, c.Base.Level, travel)
		}
	})
	onA1 := flat.Fn(func(int) {
		c.AddStatMod(flat.StatMod{Key: a1, Dur: 4 * 60, Stat: attributes.EM, Val: 50})
	})
	c.Aim = func(p flat.Params) flat.Anim {
		hold := param(p, "hold", attacks.AimParamLv1)
		if c.StatusIsActive(suffusion) {
			hold = attacks.AimParamLv2
		}
		travel := param(p, "travel", 10)
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		if hold != attacks.AimParamLv2 {
			s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travel)
			return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
		}
		skip := 0
		if c.StatusIsActive(suffusion) {
			skip = 142
			st.arrows--
			if st.arrows == 0 {
				c.DeleteStatus(suffusion)
			}
		}
		if cons >= 6 {
			skip += 0.9 * 60
		}
		skip = min(skip, aimedWreathHitmark)
		m := aimedWreathHitmark - skip
		s.QueueAttack(&ai, m, m+travel)
		if asc >= 1 {
			s.After(onA1, 0, m+1)
		}
		s.After(bloom, param(p, "wreath", 35), m+travel)
		a := flat.AbilAnim(aimedWreathFrames, m, action.AimState)
		a.Frames, a.Fn = nil, func(next action.Action) int { return aimedWreathFrames[next] - skip }
		a.Length -= skip
		return a
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		count := 3.0
		if s.Rand.Float64() < 0.5 {
			count = 4
		}
		s.QueueParticle(count, attributes.Dendro, c.ParticleDelay)
	}
	area := combat.NewCircleHit(s.Player(), s.Target(), nil, 6)
	inside := s.Ref.Combat.Player().IsWithinArea(area)
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Vijnana-Phala Mine",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(area),
	}
	start := flat.Fn(func(int) {
		c.AddStatus(suffusion, 12*60, false)
		st.arrows = 3
	})
	giveC2 := flat.Fn(func(int) {
		c.AddStatMod(flat.StatMod{Key: c2, Dur: 6 * 60, Stat: attributes.DendroP, Val: .2})
	})
	onC2 := flat.Fn(func(int) {
		for i := 0; i < 8*60; i += 30 {
			s.After(giveC2, 0, i)
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		m := skillRelease + param(p, "travel", 5)
		s.QueueAttack(&aiSkill, skillRelease, m, particle)
		c.SetCDWithDelay(action.ActionSkill, 12*60, 13)
		s.After(start, 0, 13)
		if cons >= 2 && inside {
			c.QueueTask(onC2, 0, m)
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAim], action.SkillState)
	}

	// burst
	aiFirst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Tanglevine Shaft",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(small),
	}
	aiSecond := aiFirst
	aiSecond.Abil = "Secondary Tanglevine Shaft"
	aiSecond.Mult = burstSecond[c.TalentBurst()]
	c.Burst = func(p flat.Params) flat.Anim {
		travel := p["travel"]
		for _, m := range burstHitmarks {
			s.QueueAttack(&aiFirst, burstRelease, m+travel)
		}
		for i, m := range burstSecondHitmarks {
			s.QueueAttack(&aiSecond, burstHitmarks[i]+travel, m+travel)
		}
		c.ConsumeEnergy(7)
		c.SetCD(action.ActionBurst, 12*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			c.AddAttackMod(a4, -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra || h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += min(c.Stat(attributes.EM)*0.0006, 0.6)
				}
			})
		}
		if cons >= 1 {
			c.AddAttackMod(c1, -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra {
					h.Stats[attributes.CR] += 0.15
				}
			})
		}
		if cons >= 4 {
			give := func(em float64) {
				for _, x := range s.Chars {
					x.AddStatMod(flat.StatMod{Key: c4, Dur: 8 * 60, Hitlag: true, Stat: attributes.EM, Val: em})
				}
			}
			s.OnUse(action.ActionBurst, func() {
				if s.Active() == c.Index {
					give(60)
				}
			})
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagElementalBurst {
					give(120)
				}
			}, flat.Burning, flat.Bloom, flat.LunarBloom, flat.Quicken, flat.Spread)
		}
	}
}
