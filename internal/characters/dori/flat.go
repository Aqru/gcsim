package dori

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Dori, newFlat, "68d9b8cce42fe684") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 29
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		n     int
		icd   [4][info.MaxChars]int // of the last bursts
		snaps [4]attributes.Stats
	}{})
	var (
		a1      = s.Key("dori-a1")
		partICD = s.Key(particleICDKey)
		c4Heal  = s.Key("dori-c4-healbonus")
		c4ER    = s.Key("dori-c4-er-bonus")
		c6      = s.Key(c6Key)
		c6CD    = s.Key(c6ICD)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && a == action.ActionSkill:
			default:
				flat.Refuse("dori %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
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

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range auto {
		at := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, 2))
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
				CanBeDefenseHalted: attackHitlagDefHalt[n][i],
				At:                 at,
			})
		}
	}
	onC6 := func(*flat.Hit) {
		if s.Active() != c.Index || !c.InfusionIsActive(c6) || c.StatusIsActive(c6CD) {
			return
		}
		c.AddStatus(c6CD, 0.1*60, true)
		s.Heal(c.Index, -1, 0.04*c.MaxHP(), c.Stat(attributes.Heal))
	}
	strike := flat.Fn(func(x int) {
		var cb flat.CB
		if x>>8 != 0 {
			cb = onC6
		}
		s.QueueAttack(&normals[x>>4&15][x&15], 0, 0, cb)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		x := n << 4
		if cons >= 6 && c.InfusionIsActive(c6) {
			x |= 1 << 8
		}
		hm := attackHitmarks[n]
		for i, m := range hm {
			c.QueueTask(strike, x|i, m)
		}
		a := c.NormalAnim(attackFrames, hm[len(hm)-1])
		c.AdvanceNormal()
		return a
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Troubleshooter Shot",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
	}
	aiAfter := aiSkill
	aiAfter.Abil = "After-Sales Service Round"
	aiAfter.Mult = skillAfter[c.TalentSkill()]
	rounds := 2
	if cons >= 1 {
		rounds++
	}
	afterSales := func(*flat.Hit) {
		for i := range rounds {
			s.QueueAttack(&aiAfter, 0, skillSalesHitmarks[i])
		}
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(h *flat.Hit) { c.AddEnergy(min(h.Stats[attributes.ER]*5, 15)) }
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1.5*60, true)
		s.QueueParticle(2, attributes.Electro, c.ParticleDelay)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if cons >= 6 {
			c.AddInfusion(c6, attributes.Electro, 228, true, 1<<attacks.AttackTagNormal|1<<attacks.AttackTagExtra|1<<attacks.AttackTagPlunge)
		}
		s.QueueAttack(&aiSkill, 0, skillRelease+travelOf(p), afterSales, onA4, particle)
		c.SetCDWithDelay(action.ActionSkill, 9*60, 16)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	area := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 5}, 10)
	lamp := area.Shape.Pos()
	inside := s.Ref.Combat.Player().IsWithinArea(area)
	dist := s.Player().Pos().Distance(lamp)
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Alcazarzaray's Exactitude: Connector DMG",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDoriBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), lamp, info.Point{Y: -dist}, 1, dist)),
	}
	aiC2 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Special Franchise (C2)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagDoriC2,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       0.5,
		At:         aiSkill.At,
	}
	reset := attacks.ICDGroupResetTimer[attacks.ICDGroupDoriBurst]
	half := func() float64 { return 0.5 }
	connect := flat.Fn(func(i int) {
		if !inside {
			return
		}
		s.QueueAttackWithSnap(&aiBurst, &st.snaps[i], c.Base.Level, 0)
		x := s.ActiveChar()
		s.DrainExternal(x.Index, 0)
		if s.F > st.icd[i][x.Index]+reset {
			dur := 25.0
			if s.SelfAuras() == 0 {
				dur = 20
			}
			s.ApplySelfInfusion(attributes.Electro, dur, 9.5*60)
			st.icd[i][x.Index] = s.F
		}
		if cons < 4 {
			return
		}
		if x.HPRatio() < 0.5 {
			x.AddHealBonusMod(c4Heal, 48, true, half)
		}
		if x.Energy/x.EnergyMax < 0.5 {
			x.AddStatMod(flat.StatMod{Key: c4ER, Dur: 48, Hitlag: true, Stat: attributes.ER, Val: 0.3})
		}
	})
	comfort := flat.Fn(func(i int) {
		if !inside {
			return
		}
		if cons >= 2 {
			s.QueueAttack(&aiC2, 0, 10)
		}
		s.Heal(c.Index, s.Active(), bursthealpp[c.TalentBurst()]*c.MaxHP()+bursthealflat[c.TalentBurst()], st.snaps[i][attributes.Heal])
		s.ActiveChar().AddEnergy(burstenergy[c.TalentBurst()])
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.n = (st.n + 1) % len(st.snaps)
		x := st.n
		c.Snapshot(&aiBurst, &st.snaps[x])
		for i := range st.icd[x] {
			st.icd[x][i] = math.MinInt32
		}
		for i := range 32 {
			s.After(connect, x, 24*i+burstHitmark)
		}
		for i := range 6 {
			s.After(comfort, x, 120*i+11)
		}
		c.ConsumeEnergy(4)
		c.SetCDWithDelay(action.ActionBurst, 1200, 1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc < 1 {
			return
		}
		s.OnReact(func(h *flat.Hit) {
			if s.Active() != h.ActorIndex || c.StatusIsActive(a1) {
				return
			}
			c.AddStatus(a1, 180, true)
			c.ReduceCD(action.ActionSkill, 60)
		}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.Quicken, flat.Aggravate, flat.Hyperbloom, flat.CrystallizeElectro, flat.SwirlElectro)
	}
}
