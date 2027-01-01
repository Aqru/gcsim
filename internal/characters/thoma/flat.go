package thoma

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

func init() { flat.RegisterChar(keys.Thoma, newFlat, "966d77cb7bef75c8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ a1 int }{})
	hps := flat.Keep(s, &flat.Slots{})
	var (
		a1      = s.Key("thoma-a1")
		a1ICD   = s.Key("thoma-a1-icd")
		partICD = s.Key(particleICDKey)
		ooyoroi = s.Key(burstKey)
		waveICD = s.Key(burstICDKey)
		c6      = s.Key("thoma-c6")
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("thoma %v with parameters", a)
		}
	}
	give := flat.Fn(func(i int) {
		s.AddShield(flat.Shield{Type: shield.ThomaSkill, Owner: c.Index, Target: -1, Ele: attributes.Pyro, HP: hps.Get(i), Expires: s.F + 8*60})
	})
	onC6 := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += .15
		}
	}
	guard := func(hp float64, stack bool) {
		if !c.StatusIsActive(a1ICD) {
			if !c.StatusIsActive(a1) {
				st.a1 = 0
			}
			st.a1 = min(st.a1+1, 5)
			c.AddStatus(a1ICD, 18, true)
			c.AddStatus(a1, 360, true)
		}
		if old := s.ShieldOf(shield.ThomaSkill); old != nil {
			if stack {
				hp += old.HP
			} else {
				hp = max(hp, old.HP)
			}
			hp = min(hp, shieldppmax[c.TalentSkill()]*c.MaxHP()+shieldflatmax[c.TalentSkill()])
		}
		s.After(give, hps.Put(hp), 1)
		if cons >= 6 {
			for _, x := range s.Chars {
				x.AddAttackMod(c6, 360, true, onC6)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n >= 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		for i, mult := range attack[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			if n == 3 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			normals[n] = append(normals[n], ai)
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i, m := range attackHitmarks[n] {
			c.QueueTask(hit, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charged[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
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
		s.QueueParticle(count, attributes.Pyro, c.ParticleDelay)
	}
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Blazing Blessing",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               skill[c.TalentSkill()],
		HitlagHaltFrames:   0.06 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 1}, 3, 270)),
	}
	bless := flat.Fn(func(int) { guard(shieldpp[c.TalentSkill()]*c.MaxHP()+shieldflat[c.TalentSkill()], false) })
	wear := flat.Fn(func(int) { s.ApplySelfInfusion(attributes.Pyro, 25, 30) })
	cd, burstCD, dur := 15*60, 20*60, 15*60
	if cons >= 1 {
		cd, burstCD = 12*60, 17*60
	}
	if cons >= 2 {
		dur = 18 * 60
	}
	c.Skill = func(flat.Params) flat.Anim {
		s.After(bless, 0, 9)
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		s.After(wear, 0, 9)
		c.SetCDWithDelay(action.ActionSkill, cd, 9)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Crimson Ooyoroi",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4)),
	}
	aiWave := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fiery Collapse",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burstproc[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 4.5, 8)),
	}
	onWave := func(*flat.Hit) {
		guard(burstshieldpp[c.TalentBurst()]*c.MaxHP()+burstshieldflat[c.TalentBurst()], true)
	}
	wave := func() {
		ai := aiWave
		if asc >= 4 {
			ai.FlatDmg = 0.022 * c.MaxHP()
		}
		s.QueueAttack(&ai, 0, 11, onWave)
		c.AddStatus(waveICD, 60, true)
	}
	c4 := flat.Fn(func(int) { c.AddEnergy(15) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.AddStatus(ooyoroi, dur, true)
		if cons >= 4 {
			s.After(c4, 0, 8)
		}
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSkill], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.AddShieldBonusMod(a1, -1, func() float64 {
				if !c.StatusIsActive(a1) {
					return 0
				}
				return float64(st.a1) * 0.05
			})
			s.OnSwap(func(int, int) { st.a1 = 0 })
		}
		s.Minazuki(c, ooyoroi, waveICD, 60, wave, func(a *flat.Char) int { return a.N0Xingqiu }, false)
	}
}
