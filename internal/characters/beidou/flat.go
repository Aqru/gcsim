package beidou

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

func init() { flat.RegisterChar(keys.Beidou, newFlat, "580dabd227838996") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 22
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		snap attributes.Stats // of the bounces: of the last burst, as there
	}{})
	var (
		q        = s.Key(burstKey)
		burstICD = s.Key(burstICDKey)
		partICD  = s.Key(particleICDKey)
		c4K      = s.Key(c4Key)
		c6K      = s.Key("beidouc6")
		a4Dmg    = s.Key("beidou-a4-dmg")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "counter" || v < 0 {
				flat.Refuse("beidou %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack
	var c4 flat.CB
	if cons >= 4 {
		aiC4 := flat.Info{
			ActorIndex: c.Index,
			Abil:       "Stunning Revenge (C4)",
			AttackTag:  attacks.AttackTagNone,
			ICDTag:     attacks.ICDTagElementalBurst,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       0.2,
		}
		c4 = func(*flat.Hit) {
			if c.StatusIsActive(c4K) {
				s.QueueAttack(&aiC4, 0, 1)
			}
		}
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 1 || n == 4 {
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
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n], c4)
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// skill
	a4Spd := flat.StatMod{Key: s.Key("beidou-a4-atkspd"), Dur: 600, Hitlag: true, Stat: attributes.AtkSpd, Val: .15}
	a4 := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += .15
		}
	}
	var aiSkill [3]flat.Info
	var particle [3]flat.CB
	for i := range aiSkill {
		aiSkill[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               "Tidecaller",
			AttackTag:          attacks.AttackTagElementalArt,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           float64(100 * (i + 1)),
			Element:            attributes.Electro,
			Durability:         50,
			Mult:               skillbase[c.TalentSkill()] + skillbonus[c.TalentSkill()]*float64(i),
			HitlagFactor:       0.01,
			HitlagHaltFrames:   skillHitlagStages[i] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, skillRadius[i])),
		}
		if i > 0 {
			aiSkill[i].Abil += fmt.Sprintf(" (Level %v)", i)
		}
		particle[i] = func(*flat.Hit) {
			if !c.StatusIsActive(partICD) {
				c.AddStatus(partICD, 0.4*60, true)
				s.QueueParticle(2+float64(i), attributes.Electro, c.ParticleDelay)
			}
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		counter := min(p["counter"], 2)
		if counter == 2 && asc >= 4 {
			c.AddAttackMod(a4Dmg, 600, true, a4)
			c.AddStatMod(a4Spd)
		}
		s.QueueAttack(&aiSkill[counter], skillHitmark, skillHitmark, particle[counter])
		s.AddShield(flat.Shield{
			Type:    shield.BeidouThunderShield,
			Owner:   c.Index,
			Target:  c.Index,
			Ele:     attributes.Electro,
			HP:      shieldPer[c.TalentSkill()]*c.MaxHP() + shieldBase[c.TalentSkill()],
			Expires: s.F + skillHitmark,
		})
		c.SetCDWithDelay(action.ActionSkill, 450, 4)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst; there is nobody to bounce to
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Stormbreaker (Initial)",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		Durability:       100,
		Mult:             burstonhit[c.TalentBurst()],
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.1 * 60,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4)),
	}
	aiBounce := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Stormbreaker (Bounce)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstproc[c.TalentBurst()],
	}
	const dur = 15 * 60
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	c6 := flat.Fn(func(int) { s.AddResistMod(c6K, 90, attributes.Electro, -0.15) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.AddStatus(q, dur, false)
		c.Snapshot(&aiBounce, &st.snap)
		if cons >= 1 {
			s.AddShield(flat.Shield{Type: shield.BeidouC1, Owner: c.Index, Target: -1, Ele: attributes.Electro, HP: .16 * c.MaxHP(), Expires: s.F + dur})
		}
		if cons >= 6 && near {
			for i := 30; i <= dur; i += 30 {
				s.After(c6, 0, i)
			}
		}
		c.ConsumeEnergy(6)
		c.SetCD(action.ActionBurst, 1200)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
				h.ActorIndex != s.Active() || !c.StatusIsActive(q) || c.StatusIsActive(burstICD) {
				return
			}
			s.QueueAttackWithSnap(&aiBounce, &st.snap, c.Base.Level, 1)
			c.AddStatus(burstICD, 60, false)
		})
		if cons >= 4 {
			s.OnHPDrain(func(d flat.Drained) {
				if d.External && s.Active() == c.Index {
					c.AddStatus(c4K, 10*60, true)
				}
			})
		}
	}
}
