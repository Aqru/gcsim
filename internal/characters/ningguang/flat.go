package ningguang

import (
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Ningguang, newFlat, "ff393600081702eb") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = attackLockout[attackTypeLeft]
	flat.Keep(s, &c.N0Xingqiu)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		prev                 attackType
		jades, reset, screen int
		snap                 attributes.Stats // of the last screen
	}{reset: -9999})
	partICD := s.Key(particleICDKey)
	c.Fields = map[string]func() int{
		"jadeCount":  func() int { return st.jades },
		"prevAttack": func() int { return int(st.prev) },
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionCharge || a == action.ActionBurst):
			case a == action.ActionBurst && (k == "jade" && v <= len(burstHitmarks) || k == "screen"):
			case a == action.ActionSkill && k == "noscreen":
			default:
				flat.Refuse("ningguang %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && asc >= 1 && st.jades > 0 {
			return 0
		}
		return -1
	}
	param := func(p flat.Params, k string, def int) int {
		if v, ok := p[k]; ok {
			return v
		}
		return def
	}

	// attack
	r := 0.5
	if cons >= 1 {
		r = 3.5
	}
	aiGem := flat.Info{
		ActorIndex:         c.Index,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           30,
		Element:            attributes.Geo,
		Durability:         50,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.5)),
	}
	var normals, charges, gems [endAttackType]flat.Info
	var chargeAnims [2][endAttackType]flat.Anim // without and with the windup skipped
	atNormal := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, r))
	atCharge := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1.5))
	const skipped = 15
	for t := range endAttackType {
		normals[t] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal (%s)", t),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   45,
			Element:    attributes.Geo,
			Durability: 25,
			Mult:       attack[c.TalentAttack()],
			At:         atNormal,
		}
		charges[t] = normals[t]
		charges[t].Abil = fmt.Sprintf("Charge (%s)", t)
		charges[t].AttackTag = attacks.AttackTagExtra
		charges[t].ICDTag = attacks.ICDTagExtraAttack
		charges[t].Mult = charge[c.TalentAttack()]
		charges[t].At = atCharge
		gems[t] = aiGem
		gems[t].Abil = fmt.Sprintf("Charge Gem (%s)", t)
		gems[t].AttackTag = attacks.AttackTagExtra
		gems[t].ICDTag = attacks.ICDTagExtraAttack
		gems[t].Mult = jade[c.TalentAttack()]
		fr := slices.Clone(chargeFrames[t])
		chargeAnims[0][t] = flat.AbilAnim(fr, slices.Min(fr), action.ChargeAttackState)
		fr = slices.Clone(fr)
		for i := range fr {
			fr[i] -= skipped
		}
		chargeAnims[1][t] = flat.AbilAnim(fr, slices.Min(fr), action.ChargeAttackState)
	}
	// gcsim gives it to both hits, which land together, and takes one of them
	gain := func(*flat.Hit) {
		if s.Active() == c.Index && st.jades != 7 {
			st.jades = min(st.jades+1, 3)
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		t := attackOptions[st.prev][s.Rand.Intn(2)]
		if s.State() == action.DashState {
			t = attackTypeLeft
		}
		land := attackHitmarks[t] + param(p, "travel", 10)
		s.QueueAttack(&normals[t], attackHitmarks[t], land, gain)
		s.QueueAttack(&normals[t], attackHitmarks[t], land)
		st.prev = t
		c.N0Xingqiu = attackLockout[t] // as in xingqiuN0Delay
		return c.NormalAnim(attackFrames[t:], attackLockout[t])
	}
	c.Charge = func(p flat.Params) flat.Anim {
		t := chargeOptions[st.prev][s.Rand.Intn(2)]
		windup, skip := 0, 0
		switch s.State() {
		case action.NormalAttackState:
			t = attackTypeLeft
			if st.prev == attackTypeRight {
				t = attackTypeRight
			}
			windup, skip = skipped, 1
		case action.ChargeAttackState:
			windup, skip = skipped, 1
		}
		travel := param(p, "travel", 10)
		at := chargeHitmarks[t] - windup
		s.QueueAttack(&charges[t], at, at+travel)
		at = chargeJadeHitmarks[t] - windup
		if st.jades == 7 {
			at = chargeC6Hitmarks[t] - windup
		}
		for range st.jades {
			s.QueueAttack(&gems[t], at, at+travel)
		}
		st.jades = 0
		return chargeAnims[skip][t]
	}

	// skill
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 3}, s.Player().Direction())
	site := s.NewSite(pos, s.Player().Direction())
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Jade Screen",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           133.2,
		Element:            attributes.Geo,
		Durability:         25,
		Mult:               skill[c.TalentSkill()],
		HitlagHaltFrames:   0.05 * 60,
		HitlagFactor:       0.05,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 5)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 6*60, true)
		n := 3.0
		if s.Rand.Float64() < .33 {
			n = 4
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	strike := flat.Fn(func(int) {
		c.Snapshot(&aiSkill, &st.snap)
		s.QueueAttackWithSnap(&aiSkill, &st.snap, c.Base.Level, 0, particle)
	})
	var gone flat.Fn
	if cons >= 2 {
		gone = func(int) {
			if st.reset <= s.F-360 && c.Cooldown(action.ActionSkill) > 0 {
				st.reset = s.F
				c.ResetCD(action.ActionSkill)
			}
		}
	}
	remove := flat.Fn(func(int) { s.Demolish(st.screen) })
	c.Skill = func(p flat.Params) flat.Anim {
		s.After(strike, 0, skillHitmark)
		c.SetCD(action.ActionSkill, 720)
		s.Build(flat.Construct{Type: construct.GeoConstructNingSkill, Key: s.F, Expiry: s.F + 1800, At: site, Over: gone}, true)
		st.screen = s.F
		if p["noscreen"] != 0 {
			s.After(remove, 0, 1)
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := aiGem
	aiBurst.Abil = "Starshatter"
	aiBurst.AttackTag = attacks.AttackTagElementalBurst
	aiBurst.ICDTag = attacks.ICDTagElementalBurst
	aiBurst.Mult = burst[c.TalentBurst()]
	aiScreen := aiBurst
	aiScreen.Abil = "Starshatter (Jade Screen Gems)"
	c.Burst = func(p flat.Params) flat.Anim {
		travel := param(p, "travel", 0)
		for i := range param(p, "jade", 6) {
			s.QueueAttack(&aiBurst, 0, burstHitmarks[i]+travel)
		}
		if s.Demolish(st.screen) {
			for range param(p, "screen", 6) {
				s.QueueAttackWithSnap(&aiScreen, &st.snap, c.Base.Level, burstHitmarks[len(burstHitmarks)-1]+30+travel)
			}
		}
		if cons >= 6 {
			st.jades = 7
		}
		c.ConsumeEnergy(3)
		c.SetCD(action.ActionBurst, 720)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			a4 := flat.StatMod{Key: s.Key("ning-screen"), Dur: 600, Hitlag: true, Stat: attributes.GeoP, Val: 0.12}
			s.OnUse(action.ActionDash, func() {
				if s.CountConstructs(construct.GeoConstructNingSkill) > 0 {
					s.ActiveChar().AddStatMod(a4)
				}
			})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				st.jades = 0
			}
		})
	}
}
