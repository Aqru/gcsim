package kirara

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

func init() { flat.RegisterChar(keys.Kirara, newFlat, "30865dba14afba3d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 13, 6
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		stacks, mines, turn int
		shield              [2]float64 // on its way
		roll, mine          attributes.Stats
	}{})
	var (
		a1ICD   = s.Key(a1IcdStatus)
		c4ICD   = s.Key(c4IcdStatus)
		kickICD = s.Key(kickParticleICDKey)
		rollICD = s.Key(rollParticleICDKey)
		expired = s.Key(mineExpired)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && (k == "hold" || k == "short_hold"):
			case a == action.ActionBurst && (k == "hits" || k == "mine_delay") && v >= 0:
			default:
				flat.Refuse("kirara %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			off := info.Point{Y: attackOffsets[n][i]}
			ap := combat.NewCircleHitOnTarget(s.Player(), off, attackHitboxes[n][0])
			if n == 1 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
			}
			normals[n] = append(normals[n], flat.Info{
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
				CanBeDefenseHalted: true,
				At:                 s.Pattern(ap),
			})
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, f := range marks {
			c.QueueTask(hit, n<<1|i, f)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		ai := flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: chargeOffsets[i]}, 2.8)),
		}
		if i == 2 {
			ai.HitlagFactor = 0.01
			ai.HitlagHaltFrames = 0.1 * 60
			ai.CanBeDefenseHalted = true
		}
		charges = append(charges, ai)
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// shield
	put := flat.Fn(func(i int) {
		s.AddShield(flat.Shield{Type: shield.KiraraSkill, Owner: c.Index, Target: -1, Ele: attributes.Dendro, HP: st.shield[i], Expires: s.F + 12*60})
	})
	perHP := func() float64 { return shieldPP[c.TalentSkill()]*c.MaxHP() + shieldFlat[c.TalentSkill()] }
	addShield := func(amt float64) {
		if x := s.ShieldOf(shield.KiraraSkill); x != nil {
			amt += x.HP
		}
		st.turn ^= 1
		st.shield[st.turn] = min(amt, maxShieldPP[c.TalentSkill()]*c.MaxHP()+maxShieldFlat[c.TalentSkill()])
		s.After(put, st.turn, 1)
	}
	skillShield := flat.Fn(func(int) {
		addShield(perHP())
		s.ApplySelfInfusion(attributes.Dendro, 25, 0.1*60)
	})
	a1 := flat.Fn(func(int) {
		if st.stacks > 0 {
			amt := perHP() * 0.2 * float64(st.stacks)
			st.stacks = 0
			addShield(amt)
		}
	})

	// skill
	c6Buff := s.StatMods(c6Status, 15*60, true, []attributes.Stat{
		attributes.PyroP, attributes.HydroP, attributes.CryoP, attributes.ElectroP,
		attributes.AnemoP, attributes.GeoP, attributes.PhyP, attributes.DendroP,
	}, func(int) float64 { return 0.12 })
	c6 := func() {
		if cons >= 6 {
			for _, x := range s.Chars {
				c6Buff(x)
			}
		}
	}
	kicked := func(*flat.Hit) {
		if !c.StatusIsActive(kickICD) {
			c.AddStatus(kickICD, 0.3*60, true)
			s.QueueParticle(3, attributes.Dendro, c.ParticleDelay)
		}
	}
	rolled := func(*flat.Hit) {
		if !c.StatusIsActive(rollICD) {
			c.AddStatus(rollICD, 4*60, true)
			s.QueueParticle(1, attributes.Dendro, c.ParticleDelay)
		}
	}
	var stack flat.CB
	if asc >= 1 {
		stack = func(*flat.Hit) {
			if !c.StatusIsActive(a1ICD) && st.stacks < 3 {
				st.stacks++
				c.AddStatus(a1ICD, 0.5*60, true)
			}
		}
	}
	aiPress := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Tail-Flicking Flying Kick",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               skillPress[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 0.5}, 2.5, 270)),
	}
	aiKick := aiPress
	aiKick.Abil, aiKick.StrikeType = "Flipclaw Strike", attacks.StrikeTypeDefault
	aiKick.Mult, aiKick.HitlagHaltFrames = flipclawDmg[c.TalentSkill()], 0.1*60
	aiKick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 2.6))
	aiRoll := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Urgent Neko Parcel",
		AttackTag:  attacks.AttackTagElementalArtHold,
		ICDTag:     attacks.ICDTagElementalArtHold,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       catDmg[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	roll := flat.Fn(func(int) { s.QueueAttackWithSnap(&aiRoll, &st.roll, c.Base.Level, 0, rolled, stack) })
	c.Skill = func(p flat.Params) flat.Anim {
		hold := min(p["hold"], 10*60)
		if p["short_hold"] == 0 && hold <= 0 {
			s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark, kicked)
			c6()
			c.QueueTask(skillShield, 0, skillPressHitmark)
			c.SetCDWithDelay(action.ActionSkill, 8*60, 12)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
		}
		ai := aiRoll
		c.Snapshot(&ai, &st.roll)
		land, a1At, cd, cdAt := skillShortHoldKickHitmark, skillShortHoldCDStart-1, int(8.2*60), skillShortHoldCDStart
		if p["short_hold"] != 0 {
			s.After(roll, 0, 17)
		} else {
			for i := 16; i <= hold+12; i += 30 {
				s.After(roll, 0, i)
			}
			land, cd, cdAt = skillHoldKickHitmark-600+hold, 8*60+hold/30*12, skillHoldCDStart-600+hold
			a1At = cdAt
		}
		ai = aiKick
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, land, kicked)
		if asc >= 1 {
			c.QueueTask(a1, 0, a1At)
		}
		c6()
		c.QueueTask(skillShield, 0, 14)
		c.SetCDWithDelay(action.ActionSkill, cd, cdAt)
		if p["short_hold"] != 0 {
			return flat.AbilAnim(skillShortHoldFrames, skillShortHoldFrames[action.ActionSwap], action.SkillState)
		}
		return flat.Anim{
			Fn:     func(next action.Action) int { return skillHoldFrames[next] - 600 + hold },
			Length: skillHoldFrames[action.InvalidAction] - 600 + hold, CanQueue: skillHoldFrames[action.ActionAttack] - 600 + hold, State: action.SkillState,
		}
	}

	// burst
	aiBox := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Secret Art: Surprise Dispatch",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 3}, s.Player().Direction()), nil, 6)),
	}
	aiMine := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Cat Grass Cardamom Explosion",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               cardamom[c.TalentBurst()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 2)),
	}
	snapMine := flat.Fn(func(int) {
		ai := aiMine
		c.Snapshot(&ai, &st.mine)
	})
	box := flat.Fn(func(int) {
		c.AddStatus(expired, 12*60, true)
		s.QueueAttack(&aiBox, 0, 0)
	})
	mines := flat.Fn(func(n int) {
		for range n {
			s.QueueAttackWithSnap(&aiMine, &st.mine, c.Base.Level, 0)
		}
		st.mines = max(st.mines-n, 0)
	})
	rest := flat.Fn(func(int) {
		for i := range st.mines {
			s.QueueAttackWithSnap(&aiMine, &st.mine, c.Base.Level, i*9*2)
		}
		st.mines = 0
	})
	c.Burst = func(p flat.Params) flat.Anim {
		st.mines = 6
		if cons >= 1 {
			st.mines += min(int(c.MaxHP()/8000), 4)
		}
		n, ok := p["hits"]
		if !ok {
			n = 2
		}
		delay, ok := p["mine_delay"]
		if !ok {
			delay = 180
		}
		c.QueueTask(snapMine, 0, mineSnapshot)
		c.QueueTask(box, 0, boxHitmark)
		c.QueueTask(mines, min(n, st.mines), delay)
		c.QueueTask(rest, 0, 80+12*60)
		c6()
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	aiC4 := aiMine
	aiC4.Abil, aiC4.Mult, aiC4.IsDeployable = "Steed of Skanda", 2, false
	aiC4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2))
	return func() {
		if asc >= 4 {
			c.AddAttackMod(s.Key("kirara-a4-skill"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
					h.Stats[attributes.DmgP] += c.MaxHP() * 0.001 * 0.004
				}
			})
			c.AddAttackMod(s.Key("kirara-a4-burst"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += c.MaxHP() * 0.001 * 0.003
				}
			})
		}
		if cons >= 4 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				default:
					return
				}
				if c.StatusIsActive(c4ICD) || s.ShieldOf(shield.KiraraSkill) == nil {
					return
				}
				s.QueueAttack(&aiC4, 0, 0)
				c.AddStatus(c4ICD, 3.8*60, true)
			})
		}
	}
}
