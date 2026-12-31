package aloy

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

func init() { flat.RegisterChar(keys.Aloy, newFlat, "032c5c0c146fe9f4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	st := flat.Keep(s, &struct {
		coils, coilICD int
		left           int // when she last left the field
		ice, stacks    int // the start of rushing ice and the stacks of a4
	}{})
	ice := s.Key(rushingIceKey)
	c.Fields = map[string]func() int{"coil": func() int { return st.coils }}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim || a == action.ActionSkill):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv1):
			case a == action.ActionSkill && (k == "bomblets" || k == "bomb_delay" && v >= 0):
			default:
				flat.Refuse("aloy %v[%v=%v]", a, k, v)
			}
		}
	}
	or := func(p flat.Params, k string, v int) int {
		if x, ok := p[k]; ok {
			return x
		}
		return v
	}

	// attack
	at := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 0.1, 1))
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         at,
			})
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		travel, marks := or(p, "travel", 10), attackHitmarks[n]
		for i, m := range marks {
			ai := normals[n][i]
			if c.StatusIsActive(ice) {
				ai.ICDTag = attacks.ICDTagNormalAttack
			}
			s.QueueAttack(&ai, m, m+travel)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Cryo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1)),
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold := or(p, "hold", attacks.AimParamLv1)
		m := aimedHitmarks[hold]
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, m, m+or(p, "travel", 10))
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// skill
	aiBomb := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Freeze Bomb",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillMain[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 4)),
	}
	aiBomblet := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Chillwater Bomblets",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagElementalArt,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Cryo,
		Durability:         25,
		Mult:               skillBomblets[c.TalentSkill()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
	}
	particle := func(*flat.Hit) { s.QueueParticle(5, attributes.Cryo, c.ParticleDelay) }
	grow := flat.Fn(func(src int) {
		if st.ice == src {
			st.stacks++
		}
	})
	a1K, a4K, naK := s.Key("aloy-a1"), s.Key("aloy-strong-strike"), s.Key("aloy-rushing-ice")
	naBonus := skillRushingIceNABonus[c.TalentSkill()]
	coil := func(*flat.Hit) {
		if st.coilICD > s.F || c.StatusIsActive(ice) {
			return
		}
		st.coils++
		st.coilICD = s.F + 6
		if c.Base.Ascension >= 1 {
			for _, x := range s.Chars {
				v := 0.08
				if x == c {
					v = 0.16
				}
				x.AddStatMod(flat.StatMod{Key: a1K, Dur: rushingIceDuration, Hitlag: true, Stat: attributes.ATKP, Val: v})
			}
		}
		if st.coils < 4 {
			return
		}
		st.coils = 0
		c.AddStatus(ice, rushingIceDuration, true)
		c.AddInfusion(naK, attributes.Cryo, 600, true, 1<<attacks.AttackTagNormal)
		c.AddAttackMod(naK, rushingIceDuration, true, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal {
				h.Stats[attributes.DmgP] += naBonus
			}
		})
		if c.Base.Ascension >= 4 {
			st.ice, st.stacks = s.F, 1
			c.AddStatMod(flat.StatMod{Key: a4K, Dur: rushingIceDuration, Hitlag: true, Stat: attributes.CryoP, Fn: func() float64 {
				return float64(min(st.stacks, 10)) * 0.035
			}})
			for i := range 10 {
				s.After(grow, s.F, 60*(1+i))
			}
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		travel := or(p, "travel", 5)
		s.QueueAttack(&aiBomb, skillRelease, skillRelease+travel, particle)
		for i := range or(p, "bomblets", 2) {
			s.QueueAttack(&aiBomblet, skillRelease+travel, skillRelease+travel+p["bomb_delay"]+(i+1)*6, coil)
		}
		c.SetCDWithDelay(action.ActionSkill, 20*60, 19)
		return flat.AbilAnim(skillFrames, skillRelease, action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Prophecies of Dawn",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 6.5}, 6.5)),
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, 0, burstHitmark)
		c.SetCD(action.ActionBurst, 12*60)
		c.ConsumeEnergy(2)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	fade := flat.Fn(func(int) {
		if st.left == s.F-30*60 {
			st.coils = 0
		}
	})
	return func() {
		c.AddAttackMod(s.Key("aloy-coil-stacks"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal && st.coils > 0 {
				h.Stats[attributes.DmgP] += skillCoilNABonus[st.coils-1][c.TalentSkill()]
			}
		})
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				st.left = s.F
				s.After(fade, 0, 30*60)
			}
		})
	}
}
