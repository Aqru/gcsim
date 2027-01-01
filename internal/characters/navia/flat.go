package navia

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

func init() { flat.RegisterChar(keys.Navia, newFlat, "9384dd038862abf6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 19, 19
	c.SetNumCharges(action.ActionSkill, 2)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		shrapnel   int
		big        int // the skill that goes on had three of them or more
		held, wait int
	}{})
	var (
		a1K      = s.Key(a1Key)
		partICD  = s.Key(particleICDKey)
		arkheICD = s.Key(arkheICDKey)
		burstK   = s.Key(burstKey)
		burstICD = s.Key(burstICDKey)
		c2ICD    = s.Key(c2IcdKey)
		c4K      = s.Key("navia-c4-shred")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("navia %v[%v]", a, k)
			}
		}
	}
	c.Fields = map[string]func() int{"shrapnel": func() int { return st.shrapnel }}
	physical := func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagNormal || t == attacks.AttackTagExtra || t == attacks.AttackTagPlunge
	}
	c.Infuse = func(ai *flat.Info) {
		if physical(ai.AttackTag) && c.AttackModIsActive(a1K) {
			ai.Element = attributes.Geo
		}
	}
	gain := func() { st.shrapnel = min(st.shrapnel+1, 6) }

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off := info.Point{Y: attackOffsets[n]}
		var at *flat.Pattern
		if n == 0 {
			at = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), off, attackHitboxes[n][0]))
		} else {
			at = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1]))
		}
		for i, mult := range auto[n] {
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
				IsDeployable:       n == 2,
				At:                 at,
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i := range normals[n] {
			s.QueueAttack(&normals[n][i], attackEarliestCancel[n], attackHitmarks[n][i])
		}
		a := c.NormalAnim(attackFrames, attackEarliestCancel[n])
		c.AdvanceNormal()
		return a
	}

	// burst
	onBurst := func(*flat.Hit) {
		if !c.StatusIsActive(burstICD) {
			c.AddStatus(burstICD, 2.4*60, true)
			gain()
		}
	}
	c4 := func(*flat.Hit) {
		if cons >= 4 {
			s.AddResistMod(c4K, 8*60, attributes.Geo, -0.2)
		}
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "As the Sunlit Sky's Singing Salute",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   100,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       burst[0][c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 5, 12)),
	}
	aiCannon := aiBurst
	aiCannon.Abil = "Cannon Fire Support"
	aiCannon.ICDTag, aiCannon.ICDGroup = attacks.ICDTagElementalBurst, attacks.ICDGroupNaviaBurst
	aiCannon.PoiseDMG, aiCannon.Durability = 50, 25
	aiCannon.Mult = burst[1][c.TalentBurst()]
	// it lands up to 1.2m from the enemy, which is always near enough
	aiCannon.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3))
	aiC2 := aiCannon
	aiC2.Abil = "Cannon Fire Support (C2)"
	somewhere := func() { info.CalcRandomPointFromCenter(s.Target().Pos(), 0, 1.2, s.Rand) }
	if !s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 10)) {
		flat.Refuse("navia: the enemy is too far")
	}
	cannon := flat.Fn(func(int) {
		s.Rand.Intn(1) // which enemy
		somewhere()
		s.QueueAttack(&aiCannon, 0, 9, onBurst, c4)
	})
	support := flat.Fn(func(int) {
		c.AddStatus(burstK, burstDuration, false)
		next := 0
		for i, n := 0, 1; i <= burstDuration; i, n = i+next, n+1 {
			s.After(cannon, 0, i)
			next = 42
			if n%3 == 2 {
				next = 48
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark, onBurst, c4)
		c.QueueTask(support, 0, burstDelay)
		c.ConsumeEnergy(12)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, true)
		n := 3.0
		if s.Rand.Float64() < 0.5 {
			n = 4
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	c2 := func(*flat.Hit) {
		if cons >= 2 && !c.StatusIsActive(c2ICD) {
			c.AddStatus(c2ICD, 0.25*60, true)
			somewhere()
			s.QueueAttack(&aiC2, 0, 30, onBurst, c4)
		}
	}
	addBuffs := func(x *attributes.Stats, count int) {
		excess := float64(max(count-3, 0))
		x[attributes.DmgP] += 0.15 * excess
		if cons >= 2 {
			x[attributes.CR] += 0.12 * float64(min(count, 3))
		}
		if cons >= 6 {
			x[attributes.CD] += 0.45 * excess
		}
	}
	area := combat.NewBoxHitOnTarget(s.Player(), info.Point{X: -0.20568, Y: -0.043841}, 4.0722, 11.5461)
	inArea := s.Target().IsWithinArea(area)
	var bullets [4]float64 // multiplier by the number of shrapnel
	for k := range bullets {
		hits := 0
		for _, h := range hitscans[:5+k*2] {
			if ok, _ := s.Target().AttackWillLand(combat.NewBoxHitOnTarget(s.Player(), info.Point{X: h[2], Y: h[3]}.Rotate(info.DegreesToDirection(h[1])), h[0], bulletBoxLength)); ok {
				hits++
			}
		}
		bullets[k] = skillshotgun[c.TalentSkill()] * skillMultiplier[hits]
	}
	aiSkill := aiBurst
	aiSkill.Abil, aiSkill.AttackTag = "Rosula Shardshot", attacks.AttackTagElementalArt
	aiSkill.PoiseDMG, aiSkill.Durability = 150, 25
	aiSkill.At = nil
	aiBlade := aiSkill
	aiBlade.Abil, aiBlade.StrikeType = "Surging Blade", attacks.StrikeTypePierce
	aiBlade.PoiseDMG, aiBlade.Durability = 0, 0
	aiBlade.Mult = skillblade[c.TalentSkill()]
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 3.6}, s.Player().Direction())
	if inArea {
		pos = s.Target().Pos()
	}
	aiBlade.At = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 3))
	bladeHit := flat.Fn(func(count int) {
		ai := aiBlade
		var x attributes.Stats
		c.Snapshot(&ai, &x)
		addBuffs(&x, count)
		s.QueueAttackWithSnap(&ai, &x, c.Base.Level, 0)
	})
	blade := flat.Fn(func(count int) {
		c.AddStatus(arkheICD, 7*60, true)
		c.QueueTask(bladeHit, count, 36)
	})
	a1 := func(h *flat.Hit) {
		if physical(h.AttackTag) {
			h.Stats[attributes.DmgP] += 0.4
		}
	}
	fire := flat.Fn(func(int) {
		n := st.shrapnel
		if n >= 3 {
			st.big = 1
		}
		if inArea {
			ai := aiSkill
			var x attributes.Stats
			c.Snapshot(&ai, &x)
			addBuffs(&x, n)
			ai.Mult = bullets[min(n, 3)]
			s.QueueAttackWithSnap(&ai, &x, c.Base.Level, travelDelay, particle, c2)
		}
		if !c.StatusIsActive(arkheICD) {
			c.QueueTask(blade, n, 28)
		}
		if asc >= 1 {
			c.AddAttackMod(a1K, 60*4, true, a1)
		}
		if cons >= 1 {
			c.ReduceCD(action.ActionBurst, min(n, 3)*60)
			c.AddEnergy(float64(min(n, 3) * 3))
		}
		st.shrapnel = 0
		if cons >= 6 {
			st.shrapnel = max(n-3, 0)
		}
	})
	after := func(next action.Action) int { return skillFrames[st.held][st.big][next] + st.wait }
	pull := flat.Fn(s.PullShards)
	c.Skill = func(p flat.Params) flat.Anim {
		st.big, st.held, st.wait = 0, 0, 0
		shot := skillPressCDStart
		if hold := p["hold"]; hold > 0 {
			st.held, st.wait = 1, min(hold, skillMaxHoldDuration)-1
			shot = skillHoldCDStart + st.wait
			for i := 12; i < shot; i += 30 {
				s.After(pull, s.F+shot, i)
			}
		}
		c.SetCDWithDelay(action.ActionSkill, 9*60, shot)
		c.QueueTask(fire, 0, shot)
		fr := skillFrames[st.held]
		return flat.Anim{Fn: after, Length: fr[1][action.InvalidAction] + st.wait, CanQueue: fr[0][action.ActionJump] + st.wait, State: action.SkillState}
	}

	return func() {
		if asc >= 4 {
			n := 0
			for _, x := range s.Chars {
				switch x.Base.Element {
				case attributes.Pyro, attributes.Electro, attributes.Cryo, attributes.Hydro:
					n++
				}
			}
			c.AddStatMod(flat.StatMod{Key: s.Key("navia-a4"), Dur: -1, Stat: attributes.ATKP, Val: 0.2 * float64(min(n, 2))})
		}
		icd := s.Key(lcrShrapnelICDKey)
		s.OnReact(func(*flat.Hit) {
			if !c.StatusIsActive(icd) {
				c.AddStatus(icd, 60, true)
				gain()
			}
		}, flat.LunarCrystallize)
		s.OnShielded(func(x *flat.Shield) {
			if x.Type == shield.Crystallize {
				gain()
			}
		})
	}
}
