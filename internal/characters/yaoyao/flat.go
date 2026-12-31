package yaoyao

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

func init() { flat.RegisterChar(keys.Yaoyao, newFlat, "878a27c814fe6cff") }

// flatRadish is where one falls and what it does there.
type flatRadish struct {
	hits [3]flat.Info // of the skill, of the burst, of C6
	near [3]bool      // whether they heal the active character
}

const (
	skillRadish = iota
	burstRadish
	megaRadish
)

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	type heal struct {
		amt, bonus float64
		kind       int
		near       bool
	}
	st := flat.Keep(s, &struct {
		thrown int
		snaps  [4 + 3]attributes.Stats // of the last four from the skill and of the three from the burst
		now    attributes.Stats        // for one of a1
		jumped int                     // how many the burst has made
		bursts int                     // changes when they go away
		a4     [info.MaxChars]int
		heals  [32]heal
		healed int
	}{})
	var (
		burstK  = s.Key(burstKey)
		partICD = s.Key(skillParticleICD)
		c1ICD   = s.Key(c1ICDkey)
		c2ICD   = s.Key(c2ICDkey)
		a4K     = s.Key(a4Status)
		yuegui  = s.PublicStatus("yuegui")
		c4K     = s.Key("yaoyao-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("yaoyao %v[%v]", a, k)
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 0 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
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
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		Mult:               nc[c.TalentAttack()],
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// radishes
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Radish (Skill)",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagElementalArt,
		ICDGroup:           attacks.ICDGroupYaoyaoRadishSkill,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               skillRadishDMG[c.TalentSkill()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
	}
	aiBurst := aiSkill
	aiBurst.Abil, aiBurst.AttackTag = "Radish (Burst)", attacks.AttackTagElementalBurst
	aiBurst.ICDTag, aiBurst.ICDGroup = attacks.ICDTagElementalBurst, attacks.ICDGroupYaoyaoRadishBurst
	aiBurst.Mult = burstRadishDMG[c.TalentBurst()]
	aiMega := aiSkill
	aiMega.Abil, aiMega.AttackTag = "Mega Radish", attacks.AttackTagNone
	aiMega.ICDTag, aiMega.ICDGroup, aiMega.Mult = attacks.ICDTagNone, attacks.ICDGroupDefault, 0.75
	var places [2]flatRadish // at the player, at the enemy
	for i, pos := range []info.Point{s.Player().Pos(), s.Target().Pos()} {
		p := &places[i]
		p.hits = [3]flat.Info{aiSkill, aiBurst, aiMega}
		for k := range p.hits {
			r := radishRad
			if k == megaRadish {
				r = c6MegaRadishRad
			}
			ap := combat.NewCircleHitOnTarget(pos, nil, r)
			p.hits[k].At, p.near[k] = s.Pattern(ap), s.Player().IsWithinArea(ap)
		}
	}
	c1 := flat.StatMod{Key: s.Key("yaoyao-c1"), Dur: 8 * 60, Stat: attributes.DendroP, Val: 0.15}
	var a4 flat.Fn
	a4 = func(arg int) {
		i, src := arg&3, arg>>2
		if st.a4[i] != src || !s.Chars[i].StatusIsActive(a4K) {
			return
		}
		s.Heal(c.Index, i, 0.008*c.MaxHP(), c.Stat(attributes.Heal))
		c.QueueTask(a4, arg, 60)
	}
	healFn := flat.Fn(func(i int) {
		h := st.heals[i]
		switch {
		case h.kind == burstRadish:
			s.Heal(c.Index, -1, h.amt, h.bonus)
		case h.near:
			s.Heal(c.Index, s.Active(), h.amt, h.bonus)
		}
		if !h.near || h.kind == megaRadish {
			return
		}
		x := s.ActiveChar()
		if cons >= 1 {
			x.AddStatMod(c1)
			if !c.StatusIsActive(c1ICD) {
				s.RestoreStam(15)
				c.AddStatus(c1ICD, 5*60, false)
			}
		}
		if asc >= 4 {
			x.AddStatus(a4K, 5*60, true)
			st.a4[x.Index] = s.F
			c.QueueTask(a4, s.F<<2|x.Index, 60)
		}
	})
	healIn := func(h heal, delay int) {
		st.healed = (st.healed + 1) % len(st.heals)
		st.heals[st.healed] = h
		s.After(healFn, st.healed, delay)
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 1.5*60, true)
			s.QueueParticle(1, attributes.Dendro, c.ParticleDelay)
		}
	}
	c2 := func(*flat.Hit) {
		if !c.StatusIsActive(c2ICD) {
			c.AddEnergy(3)
			c.AddStatus(c2ICD, 0.8*60, false)
		}
	}
	// drop is what a radish does when it lands; its kind depends on the burst at that moment
	drop := func(p *flatRadish, snap *attributes.Stats, ball flat.CB) {
		kind, table, lvl := skillRadish, skillRadishHealing, c.TalentSkill()
		var energy flat.CB
		if c.StatusIsActive(burstK) {
			kind, table, lvl = burstRadish, burstRadishHealing, c.TalentBurst()
			if cons >= 2 {
				energy = c2
			}
		}
		if snap == nil {
			ai := p.hits[kind]
			snap = &st.now
			c.Snapshot(&ai, snap)
		}
		healIn(heal{amt: table[0][lvl]*snap.MaxHP() + table[1][lvl], bonus: snap[attributes.Heal], kind: kind, near: p.near[kind]}, 1)
		s.QueueAttackWithSnap(&p.hits[kind], snap, c.Base.Level, 1, ball, energy)
	}
	land := flat.Fn(func(arg int) {
		i := arg >> 1
		if i < 4 {
			drop(&places[arg&1], &st.snaps[i], particle)
		} else {
			drop(&places[arg&1], &st.snaps[i], nil)
		}
	})
	sees := func(y float64) bool {
		pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: y}, s.Player().Direction())
		return s.Target().IsWithinArea(combat.NewCircleHitOnTarget(pos, nil, skillTargetingRad))
	}
	seesThrown, seesJumped := sees(2), sees(-2)
	throw := func(i int, sees bool) (place int) {
		hp := s.ActiveChar().HPRatio()
		if sees {
			s.Rand.Intn(1) // which enemy
			if hp > 0.7 {
				place = 1
			}
		}
		c.QueueTask(land, i<<1|place, travelDelay-1)
		return place
	}
	thrown := flat.Fn(func(arg int) {
		i, n := arg&3, arg>>2
		if (st.thrown-i)&3 > 1 { // no more than two stand at once
			return
		}
		p := &places[throw(i, seesThrown)]
		if cons >= 6 && (n == 2 || n == 5) {
			healIn(heal{amt: c.MaxHP() * 0.075, bonus: c.Stat(attributes.Heal), kind: megaRadish, near: p.near[megaRadish]}, c6TravelDelay)
			s.QueueAttackWithSnap(&p.hits[megaRadish], &st.snaps[i], c.Base.Level, c6TravelDelay)
		}
	})
	jumped := flat.Fn(func(arg int) {
		if arg>>2 == st.bursts {
			throw(4+arg&3, seesJumped)
		}
	})
	c4 := func() {
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: c4K, Dur: 8.8 * 60, Hitlag: true, Stat: attributes.EM, Extra: true, Val: min(c.MaxHP()*0.003, 120)})
		}
	}

	// skill
	spawn := flat.Fn(func(int) {
		st.thrown = (st.thrown + 1) & 3
		ai := aiSkill
		c.Snapshot(&ai, &st.snaps[st.thrown])
		for n, t := 0, 29; t <= 600; n, t = n+1, t+60 {
			s.QueueGadgetTask(thrown, n<<2|st.thrown, t)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.StatusAdd(yuegui, 600+yueguiThrowSpawn)
		s.After(spawn, 0, skillCDStart+yueguiThrowSpawn)
		c.SetCDWithDelay(action.ActionSkill, 15*60, skillCDStart)
		c4()
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiCast := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Moonjade Descent",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		Durability:       25,
		Mult:             burstDMG[c.TalentBurst()],
		HitlagHaltFrames: 0.02 * 60,
		HitlagFactor:     0.05,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	jump := flat.Fn(func(int) {
		if !c.StatusIsActive(burstK) || st.jumped >= 3 {
			return
		}
		ai := aiBurst
		c.Snapshot(&ai, &st.snaps[4+st.jumped])
		for t := 29; t <= burstDur; t += 60 {
			s.QueueGadgetTask(jumped, st.bursts<<2|st.jumped, t)
		}
		st.jumped++
	})
	end := flat.Fn(func(int) {
		c.DeleteStatus(burstK)
		st.jumped = 0
		st.bursts++
	})
	inReach := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, skillTargetingRad))
	a1Land := flat.Fn(func(int) { drop(&places[1], nil, nil) })
	var a1 flat.Fn
	a1 = func(int) {
		if !c.StatusIsActive(burstK) {
			return
		}
		if x := s.State(); inReach && (x == action.DashState || x == action.JumpState) {
			s.Rand.Intn(1) // which enemy
			c.QueueTask(a1Land, 0, travelDelay-1)
		}
		c.QueueTask(a1, 0, 0.6*60)
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(7)
		s.QueueAttack(&aiCast, burstInitialHitmark, burstInitialHitmark)
		s.After(jump, 0, 104)
		s.After(jump, 0, 162)
		s.After(jump, 0, 221)
		s.After(end, 0, burstDur)
		c.AddStatus(burstK, burstDur, false)
		c4()
		if asc >= 1 {
			c.QueueTask(a1, 0, 0.6*60)
		}
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			if c.StatusIsActive(burstK) {
				end(0)
			}
		})
	}
}
