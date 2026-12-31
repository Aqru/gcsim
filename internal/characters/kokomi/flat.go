package kokomi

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

func init() { flat.RegisterChar(keys.SangonomiyaKokomi, newFlat, "e100fa7348f6462f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		flat          float64
		used, swapped int
		snap          attributes.Stats
	}{})
	var (
		jelly   = s.PublicStatus("kokomiskill")
		robe    = s.PublicStatus(burstKey)
		partICD = s.Key(particleICDKey)
		c4ICD   = s.Key(c4ICDKey)
		c4      = s.Key("kokomi-c4")
		c6      = s.Key("kokomi-c6")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && a == action.ActionAttack:
			default:
				flat.Refuse("kokomi %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	bonus := func(per []float64) float64 {
		if s.StatusDuration(robe) == 0 {
			return 0
		}
		return per[c.TalentBurst()] * c.MaxHP()
	}
	wide := func() int {
		if s.StatusDuration(robe) > 0 {
			return 1
		}
		return 0
	}
	onRobe := func(*flat.Hit) {
		if s.StatusDuration(robe) == 0 {
			return
		}
		heal := burstHealPct[c.TalentBurst()]*c.MaxHP() + burstHealFlat[c.TalentBurst()]
		for _, x := range s.Chars {
			src := heal
			if cons >= 2 && x.HPRatio() <= 0.5 {
				src += 0.006 * c.MaxHP()
			}
			s.Heal(c.Index, x.Index, src, c.Stat(attributes.Heal))
		}
		if cons < 6 {
			return
		}
		for _, x := range s.Chars {
			if x.HPRatio() >= 0.8 {
				c.AddStatMod(flat.StatMod{Key: c6, Dur: 4 * 60, Stat: attributes.HydroP, Extra: true, Val: .4})
				break
			}
		}
	}
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if s.StatusDuration(robe) == 0 || c.StatusIsActive(c4ICD) {
				return
			}
			c.AddStatus(c4ICD, 0.2*60, true)
			c.AddEnergy(0.8)
		}
	}

	// attack
	var at, atCharge [2]*flat.Pattern
	for i := range at {
		at[i] = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, [...]float64{0.7, 1.2}[i]))
		atCharge[i] = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, [...]float64{3.5, 4}[i]))
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
		}
	}
	aiC1 := normals[0]
	aiC1.Abil = "At Water's Edge (C1)"
	aiC1.AttackTag = attacks.AttackTagNone
	aiC1.ICDTag = attacks.ICDTagNone
	aiC1.Mult = 0
	aiC1.At = at[1]
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		travel := travelOf(p)
		ai := normals[n]
		ai.FlatDmg = bonus(burstBonusNormal)
		ai.At = at[wide()]
		s.QueueAttack(&ai, m, m+travel, onRobe, onC4)
		if n == normalHitNum-1 && cons >= 1 && s.StatusDuration(robe) != 0 {
			ai := aiC1
			ai.FlatDmg = 0.3 * c.MaxHP()
			s.QueueAttack(&ai, m, m+travel)
		}
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := normals[0]
	aiCharge.Abil = "Charge"
	aiCharge.AttackTag = attacks.AttackTagExtra
	aiCharge.ICDTag = attacks.ICDTagNone
	aiCharge.Mult = charge[c.TalentAttack()]
	c.Charge = func(flat.Params) flat.Anim {
		windup := 0
		if s.State() == action.NormalAttackState {
			windup = 14
		}
		ai := aiCharge
		ai.FlatDmg = bonus(burstBonusCharge)
		ai.At = atCharge[wide()]
		s.QueueAttack(&ai, chargeHitmark-windup, chargeHitmark-windup, onRobe, onC4)
		a := flat.AbilAnim(chargeFrames, chargeHitmark-windup, action.ChargeAttackState)
		if windup != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return chargeFrames[next] - windup }
			a.Length -= windup
		}
		return a
	}

	// skill
	ripple := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 3}, 6)
	inside := s.Ref.Combat.Player().IsWithinArea(ripple)
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Bake-Kurage",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       skillDmg[c.TalentSkill()],
		At:         s.Pattern(ripple),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1*60, false)
		if s.Rand.Float64() < 0.67 {
			s.QueueParticle(1, attributes.Hydro, c.ParticleDelay)
		}
	}
	tick := flat.Fn(func(int) {
		ai := aiSkill
		if st.swapped > st.used && st.swapped < st.used+100 {
			ai.FlatDmg = st.flat
		} else {
			ai.FlatDmg = bonus(burstBonusSkill)
		}
		s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, 0, particle)
		if !inside {
			return
		}
		hp := st.snap.MaxHP()
		src := skillHealPct[c.TalentSkill()]*hp + skillHealFlat[c.TalentSkill()]
		if cons >= 2 && s.ActiveChar().HPRatio() <= 0.5 {
			src += 0.045 * hp
		}
		s.Heal(c.Index, s.Active(), src, st.snap[attributes.Heal])
	})
	var ticks flat.Fn
	ticks = func(src int) {
		if s.StatusDuration(jelly) == 0 || st.used > src {
			return
		}
		tick(0)
		s.After(ticks, src, 120)
	}
	c.Skill = func(flat.Params) flat.Anim {
		s.StatusAdd(jelly, 12*60+30+1)
		c.Snapshot(&aiSkill, &st.snap)
		st.swapped = -1
		st.used = s.F
		st.flat = bonus(burstBonusSkill)
		s.After(tick, 0, skillHitmark)
		s.After(ticks, s.F, skillHitmark+126)
		c.SetCDWithDelay(action.ActionSkill, 20*60, 20)
		return flat.AbilAnim(skillFrames, skillHitmark, action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Nereid's Ascension",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 50,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	a1 := flat.Fn(func(int) {
		if s.StatusDuration(jelly) > 0 {
			s.StatusAdd(jelly, 12*60+1)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.FlatDmg = burstDmg[c.TalentBurst()] * c.MaxHP()
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		s.StatusAdd(robe, 10*60)
		st.flat = bonus(burstBonusSkill)
		if asc >= 1 {
			s.After(a1, 0, 46)
		}
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: c4, Dur: 10 * 60, Stat: attributes.AtkSpd, Val: 0.1})
		}
		c.ConsumeEnergy(57)
		c.SetCDWithDelay(action.ActionBurst, 18*60, 46)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	passive := s.StatMods("kokomi-passive", -1, false, []attributes.Stat{attributes.Heal, attributes.CR}, func(i int) float64 { return [...]float64{.25, -1}[i] })
	return func() {
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && s.StatusDuration(robe) != 0 {
					h.FlatDmg += c.Stat(attributes.Heal) * 0.15 * c.MaxHP()
				}
			})
		}
		passive(c)
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				st.swapped = s.F
				st.flat = bonus(burstBonusSkill)
			}
			s.StatusDelete(robe)
		})
	}
}
