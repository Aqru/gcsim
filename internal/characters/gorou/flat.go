package gorou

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

func init() { flat.RegisterChar(keys.Gorou, newFlat, "2533fee740f12d6c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		eSrc, qSrc int
		longer     int // how many times c2 has made the burst longer
		c1ICD      int
		healDef    float64
		snap       attributes.Stats
		ai         flat.Info
	}{c1ICD: -1})
	var (
		banner  = s.PublicStatus(generalWarBannerKey)
		glory   = s.PublicStatus(generalGloryKey)
		partICD = s.Key(particleICDKey)
		a1      = s.Key(a1Key)
		c6      = s.Key(c6key)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("gorou %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	geo := 0
	for _, x := range s.Chars {
		if x.Base.Element == attributes.Geo {
			geo++
		}
	}
	bonus := func(x float64) float64 {
		if asc < 4 {
			return 0
		}
		return c.TotalDef() * x
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         box,
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travelOf(p))
		a := c.NormalAnim(attackFrames, m)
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
		Element:              attributes.Geo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     .12 * 60,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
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
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		m := aimedHitmarks[hold]
		s.QueueAttack(&ai, m, m+travelOf(p))
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// the field of the skill, which the burst has too
	eArea := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 8)
	within := func(t info.Target, p info.AttackPattern) bool { return p.Shape.PointInShape(t.Pos()) }
	inE, inQ := within(s.Target(), eArea), within(s.Target(), combat.NewCircleHitOnTarget(s.Player(), nil, 8))
	stats := []attributes.Stat{attributes.DEF}
	if geo > 2 {
		stats = append(stats, attributes.GeoP)
	}
	defend := s.StatMods(defenseBuffKey, 120, true, stats, func(i int) float64 { return [...]float64{skillDefBonus[c.TalentSkill()], 0.15}[i] })
	var field flat.Fn
	field = func(src int) {
		if st.eSrc != src || s.StatusDuration(banner) == 0 && s.StatusDuration(glory) == 0 {
			return
		}
		defend(s.ActiveChar())
		s.After(field, src, 18)
	}
	crit := [...]float64{1: 0.1, 2: 0.2, 3: 0.4, 4: 0.4}[geo]
	onC6 := func(h *flat.Hit) {
		if h.Element == attributes.Geo {
			h.Stats[attributes.CD] += crit
		}
	}
	giveC6 := func() {
		if cons < 6 {
			return
		}
		for _, x := range s.Chars {
			x.AddAttackMod(c6, 720, true, onC6)
		}
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Inuzaka All-Round Defense",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   80,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(eArea.Shape.Pos(), nil, 5)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, true)
		s.QueueParticle(2, attributes.Geo, c.ParticleDelay)
	}
	plant := flat.Fn(func(int) {
		ai := aiSkill
		ai.FlatDmg = bonus(1.56)
		s.QueueAttack(&ai, 0, 0, particle)
		if s.StatusDuration(glory) == 0 {
			st.eSrc = s.F
			s.After(field, s.F, 17)
			s.StatusAdd(banner, generalWarBannerDuration)
		}
		giveC6()
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.After(plant, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 600, 32)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Juuga: Forward Unto Victory",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   40,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		UseDef:     true,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	aiCrystal := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Crystal Collapse",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       burstTick[c.TalentBurst()],
		UseDef:     true,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5)),
	}
	near := s.Ref.Combat.ClosestEnemyWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 8), nil) != nil
	fighting := func(src int) bool { return st.qSrc == src && s.StatusDuration(glory) != 0 }
	var crystal, heal flat.Fn
	crystal = func(src int) {
		if !fighting(src) {
			return
		}
		if near {
			ai := aiCrystal
			ai.FlatDmg = bonus(0.156)
			s.QueueAttack(&ai, 0, 1)
		}
		s.PullShard(8)
		s.After(crystal, src, 90)
	}
	heal = func(src int) {
		if !fighting(src) {
			return
		}
		s.Heal(c.Index, s.Active(), st.healDef*0.5, c.Stat(attributes.Heal))
		s.After(heal, src, 90)
	}
	forward := flat.Fn(func(int) {
		ai := aiBurst
		ai.FlatDmg = bonus(0.156)
		s.QueueAttack(&ai, 0, 0)
		st.eSrc = s.F
		s.After(field, s.F, 17)
		s.StatusDelete(banner)
		s.StatusAdd(glory, generalGloryDuration)
		st.qSrc = s.F
		s.After(crystal, s.F, 90)
		if asc >= 1 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: a1, Dur: 720, Hitlag: true, Stat: attributes.DEFP, Val: .25})
			}
		}
		if cons >= 4 && geo > 1 {
			st.ai = aiBurst
			c.Snapshot(&st.ai, &st.snap)
			st.healDef = st.snap.TotalDEF()
			s.After(heal, s.F, 90)
		}
		giveC6()
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.After(forward, 0, burstHitmark)
		st.longer = 0
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if cons >= 1 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				in := inE
				if s.StatusDuration(banner) == 0 {
					if s.StatusDuration(glory) == 0 {
						return
					}
					in = inQ
				}
				if !in || st.c1ICD > s.F || h.ActorIndex == c.Index || h.Element != attributes.Geo || h.Dmg == 0 {
					return
				}
				st.c1ICD = s.F + 600
				c.ReduceCD(action.ActionSkill, 120)
			})
		}
		if cons >= 2 {
			extend := func() {
				if s.StatusDuration(glory) > 0 && st.longer < 3 {
					st.longer++
					s.StatusExtend(glory, 60)
				}
			}
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == s.Active() {
					extend()
				}
			}, flat.LunarCrystallize)
			s.OnShielded(func(x *flat.Shield) {
				if x.Type == shield.Crystallize {
					extend()
				}
			})
		}
		if cons >= 6 {
			s.OnContribution(func(h *flat.Hit) {
				if s.Chars[h.ActorIndex].AttackModIsActive(c6) {
					onC6(h)
				}
			})
		}
	}
}
