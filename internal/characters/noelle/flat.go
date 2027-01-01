package noelle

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

func init() { flat.RegisterChar(keys.Noelle, newFlat, "c8ed7fa1bfbcb89b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 24, 18
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		timer, a4 int
		atk       float64
		snap      attributes.Stats
	}{})
	var (
		buff  = s.Key(burstBuffKey)
		a1ICD = s.Key(a1IcdKey)
		c2    = s.Key("noelle-c2-dmg")
	)
	c.Check = func(a action.Action, p flat.Params) {
		// the charged attack lives by the time of the animation
		if len(p) > 0 || a == action.ActionCharge {
			flat.Refuse("noelle %v%v", a, p)
		}
	}
	c.Infuse = func(ai *flat.Info) {
		if !c.StatModIsActive(buff) {
			return
		}
		switch ai.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagPlunge, attacks.AttackTagExtra:
			ai.Element = attributes.Geo
		}
	}
	onHeal := func(h *flat.Hit) {
		if s.ShieldOf(shield.NoelleSkill) == nil {
			return
		}
		prob := healChance[c.TalentSkill()]
		if cons >= 1 && c.StatModIsActive(buff) {
			prob = 1
		}
		if s.Rand.Float64() < prob {
			s.Heal(c.Index, -1, shieldHeal[c.TalentSkill()]*h.Stats.TotalDEF()+shieldHealFlat[c.TalentSkill()], h.Stats[attributes.Heal])
		}
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			if st.a4++; st.a4 == 4 {
				st.a4 = 0
				if c.Cooldown(action.ActionSkill) > 0 {
					c.ReduceCD(action.ActionSkill, 60)
				}
			}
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

	// attack, without and with the burst
	var normals [2][normalHitNum]flat.Info
	for b := range normals {
		for n := range normals[b] {
			off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[b][n]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[b][n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(ap),
			}
			if b == 1 {
				ai.ICDTag = attacks.ICDTagNone
				if n == 2 {
					ai.HitlagHaltFrames = 0.1 * 60
				}
			}
			normals[b][n] = ai
		}
	}
	strike := flat.Fn(func(n int) {
		b := 0
		if c.StatModIsActive(buff) {
			b = 1
		}
		s.QueueAttack(&normals[b][n], 0, 0, onHeal, onA4)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		c.QueueTask(strike, n, attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Breastplate",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           100,
		Element:            attributes.Geo,
		Durability:         50,
		Mult:               shieldDmg[c.TalentSkill()],
		UseDef:             true,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2)),
	}
	aiBreak := aiSkill
	aiBreak.Abil = "Breastplate (C4)"
	aiBreak.Mult = 4
	aiBreak.UseDef = false
	aiBreak.HitlagFactor = 0.01
	aiBreak.HitlagHaltFrames = 0.15 * 60
	aiBreak.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4))
	var explode flat.Fn
	var damaged func(float64, bool)
	if cons >= 4 {
		explode = func(int) {
			st.timer = 0
			s.QueueAttack(&aiBreak, 0, 0)
		}
		damaged = func(_ float64, holds bool) {
			if !holds {
				explode(0)
			}
		}
	}
	timeOut := flat.Fn(func(int) {
		if st.timer == s.F {
			explode(0)
		}
	})
	bash := flat.Fn(func(int) { s.QueueAttack(&aiSkill, 0, 0, onHeal) })
	c.Skill = func(flat.Params) flat.Anim {
		c.Snapshot(&aiSkill, &st.snap)
		s.AddShield(flat.Shield{
			Type:    shield.NoelleSkill,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Geo,
			HP:      shieldFlat[c.TalentSkill()] + shieldDef[c.TalentSkill()]*st.snap.TotalDEF(),
			Expires: s.F + 720,
			Over:    explode,
			Damaged: damaged,
		})
		st.timer = s.F + 720
		st.a4 = 0
		c.QueueTask(bash, 0, skillHitmark)
		if cons >= 4 {
			s.After(timeOut, 0, 720)
		}
		c.SetCDWithDelay(action.ActionSkill, 24*60, 6)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	var aiBurst [2]flat.Info
	aiBurst[0] = flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Sweeping Time (Burst)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           150,
		Element:            attributes.Geo,
		Durability:         25,
		Mult:               burst[c.TalentBurst()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.15 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5)),
	}
	aiBurst[1] = aiBurst[0]
	aiBurst[1].Abil = "Sweeping Time (Skill)"
	aiBurst[1].Mult = burstskill[c.TalentBurst()]
	aiBurst[1].At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4))
	sweep := flat.Fn(func(i int) { s.QueueAttack(&aiBurst[i], 0, 0, onHeal) })
	mult, dur := defconv[c.TalentBurst()], 900+burstStart
	if cons >= 6 {
		mult += 0.5
		dur += 10 * 60
	}
	atk := flat.StatMod{Key: buff, Dur: dur, Hitlag: true, Stat: attributes.ATK, Extra: true, Fn: func() float64 { return st.atk }}
	c.Burst = func(flat.Params) flat.Anim {
		tmp := flat.Info{ActorIndex: c.Index}
		c.Snapshot(&tmp, &st.snap)
		st.atk = mult * (c.NonExtraStat(attributes.BaseDEF)*(1+c.NonExtraStat(attributes.DEFP)) + c.NonExtraStat(attributes.DEF))
		c.AddStatMod(atk)
		c.QueueTask(sweep, 0, 24)
		c.QueueTask(sweep, 1, 65)
		c.SetCD(action.ActionBurst, 900)
		c.ConsumeEnergy(8)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount <= 0 || c.StatusIsActive(a1ICD) || s.ActiveChar().HPRatio() >= 0.3 {
					return
				}
				c.AddStatus(a1ICD, 3600, false)
				tmp := flat.Info{ActorIndex: c.Index}
				c.Snapshot(&tmp, &st.snap)
				s.AddShield(flat.Shield{Type: shield.NoelleA1, Owner: c.Index, Target: s.Active(), Ele: attributes.Cryo, HP: st.snap.TotalDEF() * 4, Expires: s.F + 1200})
			})
		}
		if cons >= 2 {
			c.AddAttackMod(c2, -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra {
					h.Stats[attributes.DmgP] += .15
				}
			})
			s.AddStamPercentMod(func(a action.Action) float64 {
				if a == action.ActionCharge {
					return -.20
				}
				return 0
			})
		}
	}
}
