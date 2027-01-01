package xiangling

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
	"github.com/genshinsim/gcsim/pkg/gadget"
)

func init() { flat.RegisterChar(keys.Xiangling, newFlat, "3e54c86c0d5a35d4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	cons := c.Cons
	type snap struct {
		ai flat.Info
		st attributes.Stats
	}
	st := flat.Keep(s, &struct {
		guobas, spins int
		guoba, spin   [4]snap // more never live together
	}{})
	var (
		partICD = s.Key(particleICDKey)
		oil     = s.Key(c2Debuff)
		c1Key   = s.Key("xiangling-c1")
		c6Key   = s.Key("xiangling-c6")
		guobaOn = s.Key("xianglingguoba")
		spinOn  = s.PublicStatus("xianglingburst")
		c6On    = s.PublicStatus("xlc6")
	)

	// c2
	aiOil := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Oil Meets Fire (C2)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       .75,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
	}
	explode := flat.Fn(func(int) { s.QueueAttack(&aiOil, 0, 0) })
	c2 := func(*flat.Hit) { // of a single hit, so it never comes twice in one attack
		if !s.EnemyStatusIsActive(oil) {
			s.QueueEnemyTask(explode, 0, 120)
			s.EnemyStatus(oil, 120, true)
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionBurst], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionAttack], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           attacks.ICDGroupDefault,
				StrikeType:         attacks.StrikeTypeSpear,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, attackHitboxes[n][i][0], attackHitboxes[n][i][1])),
			})
		}
	}
	hit := flat.Fn(func(x int) {
		if cons >= 2 && x>>4 == 4 {
			s.QueueAttack(&normals[4][x&15], 0, 0, c2)
			return
		}
		s.QueueAttack(&normals[x>>4][x&15], 0, 0)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(hit, n<<4|i, m)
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

	// skill
	reach := 5.0
	if c.Base.Ascension >= 1 {
		reach *= 1.2
	}
	guoba := &panda{Gadget: gadget.New(s.Ref, info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1.3}, s.Player().Direction()), 0.2, info.GadgetTypGuoba)}
	guoba.SetDirectionToClosestEnemy()
	aiGuoba := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Guoba",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       guobaTick[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(guoba, nil, reach, 60)),
	}
	c1 := func(*flat.Hit) {
		if cons >= 1 {
			s.AddResistMod(c1Key, 6*60, attributes.Pyro, -0.15)
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1*60, false)
		s.QueueParticle(1, attributes.Pyro, c.ParticleDelay)
	}
	fire := s.AddLure(flat.Lure{Ele: attributes.Pyro, Dur: infuseDurability, Body: guoba.Shape().(*info.Circle), From: s.Pattern(combat.NewCircleHitOnTarget(guoba, nil, 5))})
	breath := flat.Fn(func(i int) {
		s.Light(fire, infuseWindow+1)
		g := &st.guoba[i]
		s.QueueAttackWithSnap(&g.ai, &g.st, c.Base.Level, 10, c1, particle)
	})
	chili := s.Key("xiangling-a4")
	pepper := flat.Fn(func(int) {
		s.ActiveChar().AddStatMod(flat.StatMod{Key: chili, Dur: 10 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.10})
	})
	summon := flat.Fn(func(a4Delay int) {
		i := st.guobas & 3
		st.guobas++
		g := &st.guoba[i]
		g.ai = aiGuoba
		ai := aiGuoba // gcsim keeps the attack as it was before the snapshot
		c.Snapshot(&ai, &g.st)
		c.AddStatus(guobaOn, 438, false)
		for _, f := range [...]int{103, 203, 303, 403} {
			s.QueueGadgetTask(breath, i, f)
		}
		if a4Delay >= 0 && c.Base.Ascension >= 4 {
			s.After(pepper, 0, 438+a4Delay)
		}
	})
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "a4_delay" {
				flat.Refuse("%v of %v of xiangling", k, a)
			}
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		a4Delay, ok := p["a4_delay"]
		if !ok {
			a4Delay = -1
		}
		s.After(summon, min(a4Delay, 10*60), 13)
		c.SetCDWithDelay(action.ActionSkill, 12*60, 13)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	var first []flat.Info
	for i := range pyronadoInitial {
		first = append(first, flat.Info{
			Abil:               fmt.Sprintf("Pyronado Hit %v", i+1),
			ActorIndex:         c.Index,
			AttackTag:          attacks.AttackTagElementalBurst,
			ICDTag:             attacks.ICDTagElementalBurst,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeDefault,
			Element:            attributes.Pyro,
			Durability:         25,
			HitlagHaltFrames:   0.03 * 60,
			HitlagFactor:       0.01,
			CanBeDefenseHalted: true,
			Mult:               pyronadoInitial[i][c.TalentBurst()],
			At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, burstRadius[i])),
		})
	}
	aiSpin := flat.Info{
		Abil:       "Pyronado",
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       pyronadoSpin[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	firstHit := flat.Fn(func(i int) { s.QueueAttack(&first[i], 0, 0) })
	spinHit := flat.Fn(func(i int) { s.QueueAttackWithSnap(&st.spin[i].ai, &st.spin[i].st, c.Base.Level, 0) })
	dur := 10 * 60
	if cons >= 4 {
		dur = 14 * 60
	}
	spinStart := flat.Fn(func(int) {
		s.StatusAdd(spinOn, dur)
		i := st.spins & 3
		st.spins++
		st.spin[i].ai = aiSpin
		c.Snapshot(&st.spin[i].ai, &st.spin[i].st)
		for d := 0; d <= dur; d += 73 {
			s.After(spinHit, i, d)
		}
		if cons >= 6 {
			s.StatusAdd(c6On, dur)
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c6Key, Dur: dur, Hitlag: true, Stat: attributes.PyroP, Val: 0.15})
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		for i, m := range burstHitmarks {
			c.QueueTask(firstHit, i, m)
		}
		c.QueueTask(spinStart, 0, 56)
		c.SetCDWithDelay(action.ActionBurst, 20*60, 18)
		c.ConsumeEnergy(24)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	return nil
}
