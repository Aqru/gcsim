package flins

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

func init() { flat.RegisterChar(keys.Flins, newFlat, "6c7dfb715232defc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 15
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	var (
		flame     = s.Key(skillKey)
		stormCD   = s.Key(spearStormCDKey)
		symphonyK = s.Key(thunderousSymphonyKey)
		partICD   = s.Key(particleICDKey)
		c1ICD     = s.Key(c1IcdKey)
		c2K       = s.Key(c2Key)
	)
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && c.StatusIsActive(flame) && !c.StatusIsActive(stormCD) ||
			a == action.ActionBurst && c.StatusIsActive(symphonyK) && c.Energy >= 30
	}
	c.Blocked = func(a action.Action) bool {
		return a == action.ActionSkill && c.StatusIsActive(flame) || a == action.ActionBurst && c.StatusIsActive(symphonyK)
	}
	lunar := func(abil string, mult float64, at info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex:       c.Index,
			Abil:             abil,
			AttackTag:        attacks.AttackTagDirectLunarCharged,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Electro,
			Mult:             mult,
			IgnoreDefPercent: 1,
			At:               s.Pattern(at),
		}
	}

	// attack; with the flame of the skill it is electro
	var normals [2][normalHitNum][]flat.Info
	for n := range attack {
		for i := range attack[n] {
			off, box := info.Point{X: attackOffsets[n][i][0], Y: attackOffsets[n][i][1]}, attackHitboxes[n][i]
			var ap info.AttackPattern
			strike := attacks.StrikeTypeSlash
			if n < 2 {
				strike = attacks.StrikeTypeSpear
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			} else {
				ap = combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			}
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         strike,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][i][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			normals[0][n] = append(normals[0][n], ai)
			ai.Abil += " (Skill)"
			ai.Element = attributes.Electro
			ai.Mult = skillAttack[n][i][c.TalentSkill()]
			ai.IgnoreInfusion = true
			normals[1][n] = append(normals[1][n], ai)
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 2*60, true)
		s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
	}
	aiC2 := lunar("The Devil's Wall (C2)", 0.5, combat.NewCircleHitOnTarget(s.Target(), nil, 2.5))
	c2 := func(*flat.Hit) { s.QueueAttack(&aiC2, 20, 20) }
	swing := flat.Fn(func(x int) { s.QueueAttack(&normals[0][x>>1][x&1], 0, 0) })
	burn := flat.Fn(func(x int) {
		var cb flat.CB
		if cons >= 2 && c.StatusIsActive(c2K) {
			c.DeleteStatus(c2K)
			cb = c2
		}
		s.QueueAttack(&normals[1][x>>1][x&1], 0, 0, particle, cb)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n, fn := c.NormalCounter, swing
		if c.StatusIsActive(flame) {
			fn = burn
		}
		marks := attackHitmarks[n]
		for i, h := range marks {
			c.QueueTask(fn, n<<1|i, h)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}
	charges := [2]flat.Info{{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDGroup:   attacks.ICDGroupPoleExtraAttack,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 4, 6)),
	}}
	charges[1] = charges[0]
	charges[1].Element, charges[1].Mult, charges[1].IgnoreInfusion = attributes.Electro, skillCharge[c.TalentSkill()], true
	c.Charge = func(flat.Params) flat.Anim {
		ai := &charges[0]
		if c.StatusIsActive(flame) {
			ai = &charges[1]
		}
		s.QueueAttack(ai, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiLight := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Arcane Light (0 dmg)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiStorm := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Northland Spearstorm",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillDmg[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 4, 6)),
	}
	stormLen := 6 * 60
	if cons >= 1 {
		stormLen = 4 * 60
	}
	flameOver := flat.Fn(func(int) { c.DeleteStatus(stormCD) })
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(flame) {
			s.QueueAttack(&aiStorm, spearStormHitmark, spearStormHitmark)
			c.AddStatus(stormCD, stormLen, false)
			c.AddStatus(symphonyK, 6*60, true)
			if cons >= 2 {
				c.AddStatus(c2K, 6*60, true)
			}
			return flat.AbilAnim(spearStormFrames, spearStormFrames[action.ActionDash], action.SkillState)
		}
		s.QueueAttack(&aiLight, skillHitmark, skillHitmark)
		c.AddStatus(flame, 10*60+skillHitmark, true)
		c.QueueTask(flameOver, 0, 10*60+skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 16*60, skillHitmark)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	lvl := c.TalentBurst()
	near := combat.NewCircleHitOnTarget(s.Player(), nil, 7)
	aiInit := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Cometh the Night (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstInit[lvl],
		At:         s.Pattern(near),
	}
	aiMid, aiFinal := lunar("Cometh the Night (Mid)", burstMid[lvl], near), lunar("Cometh the Night (Final)", burstFinal[lvl], near)
	aiSym, aiSym2 := lunar("Thunderous Symphony", symphony[lvl], near), lunar("Thunderous Symphony", symphonyExtra[lvl], near)
	mid := burstHitmarkMid[:2]
	if full {
		mid = burstHitmarkMid
	}
	night := flat.Fn(func(int) {
		s.QueueAttack(&aiInit, 0, 0)
		for _, h := range mid {
			s.QueueAttack(&aiMid, 0, h)
		}
		s.QueueAttack(&aiFinal, 0, burstHitmarkFinal)
	})
	c.Burst = func(flat.Params) flat.Anim {
		if c.StatusIsActive(symphonyK) {
			s.QueueAttack(&aiSym, symphonyHitmark, symphonyHitmark)
			if full && s.ThunderCloud() {
				s.QueueAttack(&aiSym2, symphonyHitmark, symphonyExtraHitmark)
			}
			c.ConsumeEnergyPartial(3, 30)
			c.DeleteStatus(symphonyK)
			return flat.AbilAnim(symphonyFrames, symphonyFrames[action.ActionJump], action.BurstState)
		}
		c.QueueTask(night, 0, burstHitmarkInitial)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatusIsActive(flame) {
				c.DeleteStatus(flame)
				c.DeleteStatus(stormCD)
				c.DeleteStatus(symphonyK)
			}
		})
		isCharged := func(t attacks.AttackTag) bool {
			return t == attacks.AttackTagDirectLunarCharged || t == attacks.AttackTagReactionLunarCharge
		}
		if asc >= 1 && full {
			c.AddReactBonusMod(s.Key(a1Key), -1, false, func(ai *flat.Info) float64 {
				if isCharged(ai.AttackTag) {
					return 0.2
				}
				return 0
			})
		}
		if asc >= 4 {
			scale, most := 0.08, 160.0
			if cons >= 4 {
				scale, most = 0.1, 220.0
			}
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key), Dur: -1, Stat: attributes.EM, Extra: true, Fn: func() float64 {
				return min(c.NonExtraAtk()*scale, most)
			}})
		}
		base := func() float64 { return min(c.TotalAtk()/100.0*0.007, 0.14) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectLunarCharged {
				h.BaseDmgBonus += base()
			}
		})
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagReactionLunarCharge {
				h.BaseDmgBonus += base()
			}
		})
		if cons >= 1 {
			s.OnReact(func(*flat.Hit) {
				if c.StatusIsActive(c1ICD) {
					return
				}
				c.AddEnergy(8)
				c.AddStatus(c1ICD, 5.5*60, true)
			}, flat.LunarCharged)
		}
		if cons >= 2 && full {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if s.Active() == c.Index && h.ActorIndex == c.Index && h.Element == attributes.Electro {
					s.AddResistMod(c2K, 7*60, attributes.Electro, -0.25)
				}
			})
		}
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key(c4Key), Dur: -1, Stat: attributes.ATKP, Val: 0.2})
		}
		if cons >= 6 {
			own, other := 0.35, 0.0
			if full {
				own += 0.1
				other += 0.1
			}
			up := func(h *flat.Hit) {
				if h.ActorIndex == c.Index {
					h.Elevation += own
				} else {
					h.Elevation += other
				}
			}
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectLunarCharged {
					up(h)
				}
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionLunarCharge {
					up(h)
				}
			})
		}
	}
}
