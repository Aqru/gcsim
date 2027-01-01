package aino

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

func init() { flat.RegisterChar(keys.Aino, newFlat, "072a587441f2515d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 50
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 24, 16
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	st := flat.Keep(s, &struct{ splash int }{})
	var (
		burstK  = s.Key(burstKey)
		mark    = s.Key(burstMarkKey)
		partICD = s.Key(particleICDKey)
		c1K     = s.Key(c1Key)
		c2ICD   = s.Key(c2IcdKey)
		c4ICD   = s.Key(c4IcdKey)
		c6K     = s.Key(c6Key)
	)

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 2 && i == 0 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}
	swing := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range normals[n] {
			c.QueueTask(swing, n<<1|i, marks[i])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// skill; gcsim gives the second hit its hitlag and its poise only after it has copied it
	var skills [2]flat.Info
	for i := range skills {
		center := s.Target()
		if i == 1 {
			center = s.Player()
		}
		skills[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Musecatcher %v", i),
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       skill[i][c.TalentSkill()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(center, info.Point{Y: skillOffsets[i]}, skillHitboxes[i])),
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.6*60, true)
		s.QueueParticle(3, attributes.Hydro, c.ParticleDelay)
	}
	var c4 flat.CB
	if cons >= 4 {
		c4 = func(*flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			c.AddStatus(c4ICD, 10*60, true)
			c.AddEnergy(10)
		}
	}
	catch := flat.Fn(func(i int) { s.QueueAttack(&skills[i], 0, 0, particle, c4) })
	c.Skill = func(flat.Params) flat.Anim {
		for i, h := range skillHitmarks {
			c.QueueTask(catch, i, h)
		}
		c.SetCDWithDelay(action.ActionSkill, 10*60, 13)
		if cons >= 1 {
			c.AddStatus(c1K, 15*60, true)
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	a4 := func() float64 {
		if asc < 4 {
			return 0
		}
		return c.Stat(attributes.EM) * 0.5
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Cool Your Jets Ducky",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
	}
	every, radius := 90, 1.0
	if asc >= 1 && full {
		every, radius = 42, 4
		aiBurst.ICDTag, aiBurst.ICDGroup = attacks.ICDTagAinoBurstMoonHit, attacks.ICDGroupAinoBurstMoonHit
	}
	area := combat.NewCircleHitOnTarget(s.Player(), nil, 10)
	inArea := s.Target().IsWithinArea(area)
	onEnemy := s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, radius))
	var splashes [8]*flat.Pattern // those of two bursts can be on their way together
	for i := range splashes {
		splashes[i] = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, radius))
	}
	duck := flat.Fn(func(int) {
		ai := aiBurst
		if inArea && !s.EnemyStatusIsActive(mark) {
			s.Rand.Intn(1) // which enemy
			s.EnemyStatus(mark, 0.8*60, true)
			ai.At = onEnemy
		} else {
			ai.At = splashes[st.splash&7]
			st.splash++
			s.MovePattern(ai.At, info.CalcRandomPointFromCenter(area.Shape.Pos(), 1.5, 9, s.Rand))
		}
		ai.FlatDmg = a4()
		s.QueueAttack(&ai, 0, 10)
	})
	burstOn := flat.Fn(func(int) { c.AddStatus(burstK, 14*60, false) })
	c.Burst = func(flat.Params) flat.Anim {
		for i := 0; i < 14.2*60; i += every {
			s.After(duck, 0, i+burstStart)
		}
		c.QueueTask(burstOn, 0, burstStart)
		c.SetCD(action.ActionBurst, 13.5*60)
		c.ConsumeEnergy(5)
		if cons >= 1 {
			c.AddStatus(c1K, 15*60, true)
		}
		if cons >= 6 {
			c.AddStatus(c6K, 15*60, true)
		}
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 1 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: s.Key(c1Key + "-buff"), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					if x != c && s.Active() != x.Index || !c.StatusIsActive(c1K) {
						return 0
					}
					return 80
				}})
			}
		}
		if cons >= 2 {
			aiC2 := flat.Info{
				ActorIndex: c.Index,
				Abil:       "Cool Your Jets Ducky (C2)",
				AttackTag:  attacks.AttackTagElementalBurst,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Hydro,
				Durability: 25,
				Mult:       0.25,
				At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5)),
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				if s.Active() == c.Index || h.ActorIndex != s.Active() || !c.StatusIsActive(burstK) || c.StatusIsActive(c2ICD) {
					return
				}
				c.AddStatus(c2ICD, 5*60, true)
				ai := aiC2
				ai.FlatDmg = c.Stat(attributes.EM) + a4()
				s.QueueAttack(&ai, 0, 10)
			})
		}
		if cons >= 6 {
			buff := 0.15
			if full {
				buff += 0.2
			}
			for _, x := range s.Chars {
				x.AddReactBonusMod(s.Key(c6Key+"-buff"), -1, false, func(ai *flat.Info) float64 {
					if !c.StatusIsActive(c6K) || s.Active() != x.Index {
						return 0
					}
					switch ai.AttackTag {
					case attacks.AttackTagECDamage, attacks.AttackTagBloom, attacks.AttackTagBountifulCore:
						return buff
					}
					if ai.AttackTag.IsLunar() {
						return buff
					}
					return 0
				})
			}
		}
	}
}
