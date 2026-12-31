package sara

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

func init() { flat.RegisterChar(keys.KujouSara, newFlat, "c71696b790fb40ce") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 14
	cons, asc := c.Cons, c.Base.Ascension
	var (
		cover   = s.PublicStatus(coverKey)
		partICD = s.Key(particleICDKey)
		a4ICD   = s.Key(a4ICDKey)
		c1ICD   = s.Key(c1ICDKey)
		c6      = s.Key(c6Key)
		tengu   = s.Key("sara-attack-buff")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("sara %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	c1 := func() {
		if c.StatusIsActive(c1ICD) {
			return
		}
		c.AddStatus(c1ICD, 180, true)
		c.ReduceCD(action.ActionSkill, 60)
	}
	onC6 := func(h *flat.Hit) {
		if h.Element == attributes.Electro {
			h.Stats[attributes.CD] += 0.6
		}
	}
	buff := flat.Fn(func(int) {
		x := s.ActiveChar()
		x.AddStatMod(flat.StatMod{Key: tengu, Dur: 360, Hitlag: true, Stat: attributes.ATK, Extra: true, Val: atkBuff[c.TalentSkill()] * c.Stat(attributes.BaseATK)})
		s.DrainExternal(x.Index, 0)
		if cons >= 1 {
			c1()
		}
		if cons >= 6 {
			x.AddAttackMod(c6, 360, true, onC6)
		}
	})
	lands := func(ap info.AttackPattern) bool {
		ok, _ := s.Player().AttackWillLand(ap)
		return ok
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			if c.StatusIsActive(a4ICD) {
				return
			}
			c.AddStatus(a4ICD, 180, true)
			e := 1.2 * c.NonExtraStat(attributes.ER)
			for _, x := range s.Chars {
				x.AddEnergy(e)
			}
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.1*60, false)
		s.QueueParticle(3, attributes.Electro, c.ParticleDelay)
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
		Element:              attributes.Electro,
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
	ambushAP := combat.NewCircleHit(s.Player(), s.Target(), nil, 6)
	aiAmbush := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Tengu Juurai: Ambush",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(ambushAP),
	}
	ambushed := lands(ambushAP)
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		fr, m, travel := aimedFrames[hold], aimedHitmarks[hold], travelOf(p)
		a1 := asc >= 1 && s.StatusDuration(cover) > 0 && hold == attacks.AimParamLv1
		if a1 {
			ai.Abil = "Fully-Charged Aimed Shot (A1)"
			fr, m = aimedA1Frames, aimedA1Hitmark
		}
		s.QueueAttack(&ai, m, m+travel)
		if a1 {
			s.QueueAttack(&aiAmbush, m, m+travel+90, onA4, particle)
			if ambushed {
				s.After(buff, 0, m+travel+90+1)
			}
			s.StatusDelete(cover)
		}
		return flat.AbilAnim(fr, m, action.AimState)
	}

	// skill
	c2AP := combat.NewCircleHitOnTarget(s.Player(), nil, 6)
	aiC2 := aiAmbush
	aiC2.Abil = "Tengu Juurai: Ambush (C2)"
	aiC2.StrikeType = attacks.StrikeTypeDefault
	aiC2.Mult = 0.3 * skill[c.TalentSkill()]
	aiC2.At = s.Pattern(c2AP)
	c2Lands := lands(c2AP)
	c.Skill = func(flat.Params) flat.Anim {
		s.StatusAdd(cover, 18*60)
		if cons >= 2 {
			s.QueueAttack(&aiC2, 50, c2Hitmark, onA4)
			if c2Lands {
				s.After(buff, 0, c2Hitmark+1)
			}
		}
		c.SetCDWithDelay(action.ActionSkill, 600, 7)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
	}

	// burst
	var onC1 flat.CB
	if cons >= 1 {
		onC1 = func(*flat.Hit) { c1() }
	}
	center := s.Target().Pos()
	firstAP := combat.NewCircleHitOnTarget(center, nil, 6)
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Tengu Juurai: Titanbreaker",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstMain[c.TalentBurst()],
		At:         s.Pattern(firstAP),
	}
	firstLands := lands(firstAP)
	type cluster struct {
		ai    flat.Info
		at    int
		lands bool
	}
	var clusters []cluster
	count := 4.0
	if cons >= 4 {
		count = 6
	}
	for i := 0.0; i < count; i++ {
		direction := info.DegreesToDirection(i * (360 / count)).Rotate(s.Player().Direction())
		for j := range 6 {
			ap := combat.NewCircleHitOnTarget(info.CalcOffsetPoint(center, info.Point{Y: 3.6 + 1.35*float64(j)}, direction), nil, 3)
			x := cluster{aiBurst, burstClusterHitmark + 18*j, lands(ap)}
			x.ai.Abil = "Tengu Juurai: Stormcluster"
			x.ai.ICDTag = attacks.ICDTagElementalBurst
			x.ai.Mult = burstCluster[c.TalentBurst()]
			x.ai.At = s.Pattern(ap)
			clusters = append(clusters, x)
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstStart, burstInitialHitmark, onC1)
		if firstLands {
			s.After(buff, 0, burstInitialHitmark+1)
		}
		for i := range clusters {
			x := &clusters[i]
			s.QueueAttack(&x.ai, burstStart, x.at, onC1)
			if x.lands {
				s.After(buff, 0, x.at+1)
			}
		}
		c.SetCDWithDelay(action.ActionBurst, 20*60, burstStart)
		c.ConsumeEnergy(50)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	if cons < 6 {
		return nil
	}
	return func() {
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagReactionLunarCharge && s.Chars[h.ActorIndex].AttackModIsActive(c6) {
				h.Stats[attributes.CD] += 0.6
			}
		})
	}
}
