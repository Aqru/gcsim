package yelan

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

func init() { flat.RegisterChar(keys.Yelan, newFlat, "cb9cfcab3e0259d4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 9, 6
	cons := c.Cons
	if cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	st := flat.Keep(s, &struct {
		breakthrough bool
		c2icd        int
		c6count      int
		c4count      int
		c4HP         float64
		a4At         int
	}{breakthrough: true})

	var (
		dice    = s.Key(burstKey)
		diceICD = s.Key(burstICDKey)
		partICD = s.Key(particleICDKey)
		c4Key   = s.Key("yelanc4")
		c4Mod   = s.Key("yelan-c4")
		a4Key   = s.Key("yelan-a4")
		c6Key   = s.PublicStatus(c6Status)
	)

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	barbAttack := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Breakthrough Barb",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 4)),
	}
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				ICDTag:     attacks.ICDTagNone,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         box,
			})
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		n := c.NormalCounter
		marks := attackHitmarks[n]
		if cons >= 6 && s.StatusDuration(c6Key) > 0 {
			ai := barbAttack
			ai.FlatDmg = barb[c.TalentAttack()] * c.MaxHP() * 1.56
			for _, m := range marks {
				st.c6count++
				if st.c6count >= 5 {
					s.StatusDelete(c6Key)
				}
				s.QueueAttack(&ai, m, m+travel)
			}
		} else {
			for i, m := range marks {
				s.QueueAttack(&normals[n][i], m, m+travel)
			}
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// aim
	aiBarb := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Breakthrough Barb",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagYelanBreakthrough,
		ICDGroup:   attacks.ICDGroupYelanBreakthrough,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 6)),
	}
	aims := [2]flat.Info{}
	aims[1] = flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fully-Charged Aimed Shot",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       fullaim[c.TalentAttack()],
		At:         box,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		weak := p["weakspot"] == 1
		if st.breakthrough && hold == attacks.AimParamLv1 {
			st.breakthrough = false
			ai := aiBarb
			ai.FlatDmg = barb[c.TalentAttack()] * c.MaxHP()
			ai.HitWeakPoint = weak
			s.QueueAttack(&ai, aimedBarbHitmark, aimedBarbHitmark+travel)
			return flat.AbilAnim(aimedBarbFrames, aimedBarbHitmark, action.AimState)
		}
		ai := aims[hold]
		ai.HitWeakPoint = weak
		s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travel)
		return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Depth-Clarion Dice",
		AttackTag:        attacks.AttackTagElementalBurst,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypePierce,
		Element:          attributes.Hydro,
		Durability:       50,
		HitlagHaltFrames: 0.05 * 60,
		HitlagFactor:     0.05,
		IsDeployable:     true,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{X: -1.5, Y: -1.7}, 6)),
	}
	a4mods := make([]func(h *flat.Hit), len(s.Chars))
	for i := range s.Chars {
		a4mods[i] = func(h *flat.Hit) {
			if s.Active() == i {
				h.Stats[attributes.DmgP] += min(float64((s.F-st.a4At)/60)*0.035+0.01, 0.5)
			}
		}
	}
	burstStart := flat.Fn(func(int) {
		c.AddStatus(dice, 15*60, false)
		if c.Base.Ascension < 4 {
			return
		}
		st.a4At = s.F
		for i, x := range s.Chars {
			x.AddAttackMod(a4Key, 15*60, false, a4mods[i])
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.FlatDmg = burst[c.TalentBurst()] * c.MaxHP()
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		s.After(burstStart, 0, burstHitmark)
		if cons >= 6 {
			s.StatusAdd(c6Key, 20*60)
			st.c6count = 0
		}
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	aiThrow := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Exquisite Throw",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagYelanBurst,
		ICDGroup:   attacks.ICDGroupYelanBurst,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.5)),
	}
	throw := func() {
		hp := c.MaxHP()
		ai := aiThrow
		ai.FlatDmg = burstDice[c.TalentBurst()] * hp
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		for i := range 3 {
			s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, burstTravel+i*6)
		}
		if cons >= 2 && st.c2icd <= s.F {
			ai.Abil = "Exquisite Throw (C2)"
			ai.ICDTag = attacks.ICDTagNone
			ai.ICDGroup = attacks.ICDGroupDefault
			ai.FlatDmg = 14.0 / 100 * hp
			st.c2icd = s.F + 1.8*60
			s.QueueAttack(&ai, 0, c2Hitmark)
		}
	}
	wave := func() {
		throw()
		c.AddStatus(diceICD, 60, true)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lingering Lifeline",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		s.QueueParticle(4, attributes.Hydro, c.ParticleDelay)
	}
	skillCB := func(*flat.Hit) {
		if s.Rand.Float64() < 0.34 {
			st.breakthrough = true
		}
		if c.StatusIsActive(dice) {
			throw()
		}
	}
	skillFlat := flat.Keep(s, new(float64))
	explode := flat.Fn(func(int) {
		st.c4count++
		if cons >= 4 {
			c.AddStatus(c4Key, 25*60, true)
		}
		ai := aiSkill
		ai.FlatDmg = *skillFlat
		s.QueueAttack(&ai, 1, 1, particle, skillCB)
		if cons >= 4 && st.c4count > 0 {
			hp := min(float64(st.c4count)*0.1, 0.4)
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c4Mod, Dur: 25 * 60, Hitlag: true, Stat: attributes.HPP, Val: hp})
			}
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		*skillFlat = skill[c.TalentSkill()] * c.MaxHP()
		if !c.StatusIsActive(c4Key) {
			st.c4count = 0
		}
		s.After(explode, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 600, skillHitmark-2)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim) && v >= 0:
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("yelan %v[%v=%v]", a, k, v)
			}
		}
	}

	return func() {
		if c.Base.Ascension >= 1 {
			eles := map[attributes.Element]bool{}
			for _, x := range s.Chars {
				eles[x.Base.Element] = true
			}
			hp := float64(len(eles)) * 0.06
			if len(eles) >= 4 {
				hp = 0.3
			}
			c.AddStatMod(flat.StatMod{Key: s.Key("yelan-a1"), Dur: -1, Stat: attributes.HPP, Val: hp})
		}
		s.Minazuki(c, dice, diceICD, 60, wave, func(a *flat.Char) int { return a.N0Yelan }, false)
	}
}
