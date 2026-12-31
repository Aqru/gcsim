package baizhu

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

func init() { flat.RegisterChar(keys.Baizhu, newFlat, "e379867aeccf06d8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 8, 5
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ skill attributes.Stats }{}) // of the last skill, for the later hits of the one before it too
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("baizhu %v[%v]", a, k)
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		at := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, attackHitboxes[n][0], attackHitboxes[n][1]))
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:   c.Index,
				Abil:         fmt.Sprintf("Normal %v", n),
				AttackTag:    attacks.AttackTagNormal,
				ICDTag:       attacks.ICDTagNormalAttack,
				StrikeType:   attacks.StrikeTypeDefault,
				Element:      attributes.Dendro,
				Durability:   25,
				Mult:         mult[c.TalentAttack()],
				HitlagFactor: 0.01,
				At:           at,
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), s.Target(), 2.3)),
	}
	const windup = 14 // that a normal attack before it saves
	afterNormal := make([]int, len(chargeFrames))
	for i, f := range chargeFrames {
		afterNormal[i] = f - windup
	}
	c.Charge = func(flat.Params) flat.Anim {
		m, fr := chargeHitmark, chargeFrames
		if s.State() == action.NormalAttackState {
			m, fr = m-windup, afterNormal
		}
		s.QueueAttack(&aiCharge, m, m)
		return flat.AbilAnim(fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// seamless shields
	a4K := s.Key("baizhu-a4")
	a4 := func(ai *flat.Info) float64 {
		limitHP := min(c.MaxHP()/1000.0, 50)
		if ai.Catalyzed {
			return limitHP * 0.008
		}
		switch ai.AttackTag {
		case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon, attacks.AttackTagBurningDamage:
			return limitHP * 0.02
		case attacks.AttackTagDirectLunarBloom:
			return limitHP * 0.007
		}
		return 0
	}
	aiVein := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Spiritvein Damage",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burstAtk[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5)),
	}
	gone := flat.Fn(func(int) { // a shield breaks, expires or gives its place to the next
		s.Heal(c.Index, s.Active(), burstHealPP[c.TalentBurst()]*c.MaxHP()+burstHealFlat[c.TalentBurst()], c.Stat(attributes.Heal))
		if asc >= 4 {
			s.ActiveChar().AddReactBonusMod(a4K, 6*60, true, a4)
		}
		if cons >= 6 {
			aiVein.FlatDmg = c.MaxHP() * 0.08
		}
		s.QueueAttack(&aiVein, burstTickRelease, burstTickRelease+burstTickTravel)
	})
	damaged := func(_ float64, holds bool) {
		if !holds {
			gone(0)
		}
	}
	summon := flat.Fn(func(int) {
		s.AddShield(flat.Shield{
			Type: shield.BaizhuBurst, Owner: c.Index, Target: -1, Ele: attributes.Dendro,
			HP:      burstShieldPP[c.TalentBurst()]*c.MaxHP() + burstShieldFlat[c.TalentBurst()],
			Expires: s.F + burstShieldExpiry, Over: gone, Damaged: damaged,
		})
	})
	var c6 flat.CB
	if cons >= 6 {
		c6 = func(*flat.Hit) { summon(0) }
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Universal Diagnosis",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skillDamage[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.6)),
	}
	particle := func(*flat.Hit) {
		n := 3.0
		if s.Rand.Float64() < 0.50 {
			n = 4
		}
		s.QueueParticle(n, attributes.Dendro, c.ParticleDelay)
	}
	skillHeal := func() float64 { return skillHealPP[c.TalentSkill()]*c.MaxHP() + skillHealFlat[c.TalentSkill()] }
	healAll := flat.Fn(func(int) { s.Heal(c.Index, -1, skillHeal(), c.Stat(attributes.Heal)) })
	back := flat.Fn(func(int) { s.After(healAll, 0, skillReturnTravel) })
	last := func(*flat.Hit) {
		s.Rand.Intn(1) // which enemy
		s.After(back, 0, skillTickInterval)
		s.QueueAttackWithSnap(&aiSkill, &st.skill, c.Base.Level, skillTickInterval)
	}
	second := func(*flat.Hit) {
		s.Rand.Intn(1)
		s.QueueAttackWithSnap(&aiSkill, &st.skill, c.Base.Level, skillTickInterval, last)
	}
	c.Skill = func(flat.Params) flat.Anim {
		ai := &aiSkill
		c.Snapshot(ai, &st.skill)
		s.QueueAttackWithSnap(ai, &st.skill, c.Base.Level, skillFirstHitmark, particle, second, c6)
		c.SetCDWithDelay(action.ActionSkill, 10*60, 23)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	c4 := flat.StatMod{Key: s.Key("baizhu-c4"), Dur: 900, Hitlag: true, Stat: attributes.EM, Val: 80}
	c.Burst = func(flat.Params) flat.Anim {
		s.After(summon, 0, burstFirstShield)
		for i := range 5 {
			s.After(summon, 0, burstFirstShield+burstFirstRefresh+burstRefreshRate*i)
		}
		if cons >= 4 {
			for _, x := range s.Chars {
				x.AddStatMod(c4)
			}
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(5)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key("baizhu-a1-heal-bonus"), Dur: -1, Stat: attributes.Heal, Fn: func() float64 {
				if s.ActiveChar().HPRatio() < 0.5 {
					return 0.2
				}
				return 0
			}})
			c.AddStatMod(flat.StatMod{Key: s.Key("baizhu-a1-dendro-dmg"), Dur: -1, Stat: attributes.DendroP, Fn: func() float64 {
				if s.ActiveChar().HPRatio() >= 0.5 {
					return 0.25
				}
				return 0
			}})
		}
		if cons >= 1 {
			c.SetNumCharges(action.ActionSkill, 2)
		}
		if cons >= 2 {
			icd := s.Key(c2ICDKey)
			aiC2 := aiSkill
			aiC2.Abil, aiC2.ICDGroup, aiC2.Mult = "Gossamer Sprite: Splice. (C2)", attacks.ICDGroupBaizhuC2, 2.5
			heal := flat.Fn(func(int) { s.Heal(c.Index, s.Active(), skillHeal()*0.2, c.Stat(attributes.Heal)) })
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() || c.StatusIsActive(icd) {
					return
				}
				s.QueueAttack(&aiC2, 0, skillFirstHitmark, c6)
				s.After(heal, 0, skillReturnTravel)
				c.AddStatus(icd, 60*5, false)
			})
		}
	}
}
