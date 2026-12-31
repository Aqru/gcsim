package geo

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 60
	c.Flies = true // gcsim has no plunge of theirs
	moon := common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ moon, wall, c4 int }{})
	var (
		rockICD   = s.Key(rockfellICDKey)
		rockBonus = s.Key(rockfellShieldKey)
		moonICD   = s.Key(trueMoonStackICDKey)
		c1Key     = s.Key("geo-traveler-c1")
	)
	c.Fields = map[string]func() int{"tags.wall": func() int { return st.wall }}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && (k == "short_hold" || k == "no_meteorite"):
			case a == action.ActionBurst && k == "hits" && v <= 10:
			case a == action.ActionBurst && k == "construct_limit" && v <= 4:
			default:
				flat.Refuse("travelergeo %v[%v=%v]", a, k, v)
			}
		}
	}

	moves := common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	}
	if asc >= 4 {
		aiA4 := flat.Info{
			ActorIndex:     c.Index,
			Abil:           "Frenzied Rockslide (A4)",
			AttackTag:      attacks.AttackTagNormal,
			StrikeType:     attacks.StrikeTypeBlunt,
			PoiseDMG:       13.5,
			Element:        attributes.Geo,
			Durability:     25,
			Mult:           0.6,
			IgnoreInfusion: true,
			At:             s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.2}, 2.4)),
		}
		slide := flat.Fn(func(int) { s.QueueAttack(&aiA4, 0, 0) })
		moves.Final = func() { c.QueueTask(slide, 0, a4Hitmark[gender]) }
	}
	rockAt := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3.2))
	stronger := func() float64 { return 0.2 }
	onRock := func(*flat.Hit) { s.AddShieldBonusMod(rockBonus, 15*60, stronger) }
	rockNames := [...]string{"Charge 0 (Rockfell)", "Charge 1 (Rockfell)"}
	moves.OnCharge = func(hits *[2]flat.Info) flat.CB {
		if st.moon < 3 || c.StatusIsActive(rockICD) {
			return nil
		}
		st.moon = 0
		c.AddStatus(rockICD, 15*60+chargeHitmarks[gender][0], true)
		for i := range hits {
			ai := &hits[i]
			ai.Abil = rockNames[i]
			ai.Mult += 1.2
			ai.Element = attributes.Geo
			ai.IgnoreInfusion = true
			ai.ICDTag = attacks.ICDTagTravelerEnhancedCA
			ai.HitlagHaltFrames = 0.05 * 60
			ai.HitlagFactor = 0.05
			ai.CanBeDefenseHalted = true
			ai.At = rockAt
		}
		return onRock
	}
	common.FlatTraveler(s, c, gender, moves)

	// skill
	stoneAt := s.Target().Pos()
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Starfell Sword",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           133.2,
		Element:            attributes.Geo,
		Durability:         50,
		Mult:               skill[c.TalentSkill()],
		HitlagFactor:       0.05,
		HitlagHaltFrames:   0.05 * 60,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(stoneAt, nil, 3)),
	}
	particle := func(*flat.Hit) {
		n := 3.0
		if s.Rand.Float64() < 0.33 {
			n = 4
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	var broken flat.Fn
	if cons >= 2 {
		aiC2 := aiSkill
		aiC2.Abil = "Rockcore Meltdown"
		broken = func(int) { s.QueueAttack(&aiC2, 0, 0) }
	}
	stone := s.NewSite(stoneAt, s.Player().Direction())
	stoneLife, wallLife, c1Ticks := 30*60, 15*60, 15
	if cons >= 6 {
		stoneLife, wallLife, c1Ticks = stoneLife+600, wallLife+300, 20
	}
	fall := flat.Fn(func(int) {
		s.Build(flat.Construct{Type: construct.GeoConstructTravellerSkill, Key: s.F, Expiry: s.F + stoneLife, At: stone, Over: broken}, false)
	})
	skillCD := 8 * 60
	if asc >= 1 {
		skillCD -= 2 * 60
	}
	c.Skill = func(p flat.Params) flat.Anim {
		short := min(max(p["short_hold"], 0), 1)
		s.QueueAttack(&aiSkill, 24, skillHitmark[short], particle)
		if p["no_meteorite"] != 1 {
			s.After(fall, 0, skillHitmark[short])
		}
		c.SetCDWithDelay(action.ActionSkill, skillCD, skillCDStart[short])
		return flat.AbilAnim(skillFrames[short][gender], skillCanQueueAfter[short][gender], action.SkillState)
	}

	// burst
	player := s.Player()
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Wake of Earth",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagTravelerWakeOfEarth,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   100,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(player.Pos(), nil, 6)),
	}
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(h *flat.Hit) { // once for a cast, whose frame is that of the snapshot
			if st.c4 != h.From {
				st.c4 = h.From
				c.AddEnergy(5)
			}
		}
	}
	var gone flat.Fn
	if cons >= 1 {
		gone = func(int) { st.wall = 0 }
	}
	var walls [4]*flat.Site
	for i, off := range [...]info.Point{{X: 2.75, Y: 6.67}, {X: 2.75, Y: -6.67}, {X: -2.75, Y: -6.67}, {X: -2.75, Y: 6.67}} {
		dir := info.DegreesToDirection(22.5 + 90*float64(i)).Rotate(player.Direction())
		walls[i] = s.NewSite(info.CalcOffsetPoint(player.Pos(), off, player.Direction()), dir)
	}
	var c1 flat.Fn
	c1 = func(tick int) {
		if s.CountConstructs(construct.GeoConstructTravellerBurst) == 0 || tick > c1Ticks {
			return
		}
		s.ActiveChar().AddStatMod(flat.StatMod{Key: c1Key, Dur: 120, Hitlag: true, Stat: attributes.CR, Val: .1})
		s.After(c1, tick+1, 60)
	}
	raise := flat.Fn(func(n int) {
		if cons >= 1 {
			st.wall = 1
			s.After(c1, 1, 60)
		}
		for i := range n {
			s.BuildFree(flat.Construct{Type: construct.GeoConstructTravellerBurst, Key: s.F, Expiry: s.F + wallLife, At: walls[i], Over: gone})
		}
	})
	c.Burst = func(p flat.Params) flat.Anim {
		hits, limit := 4, 4
		if v, ok := p["hits"]; ok {
			hits = v
		}
		if v, ok := p["construct_limit"]; ok {
			limit = max(v, 0)
		}
		var snap attributes.Stats
		c.Snapshot(&aiBurst, &snap)
		for i := 0; i < hits; i++ {
			s.QueueAttackWithSnap(&aiBurst, &snap, c.Base.Level, burstHitmark+(i+1)*15, onC4)
		}
		s.After(raise, limit, burstStart)
		c.SetCDWithDelay(action.ActionBurst, 900, burstStart)
		c.ConsumeEnergy(37)
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionDash], action.BurstState)
	}

	return func() {
		if !moon {
			return
		}
		stack := func() {
			if c.StatusIsActive(moonICD) {
				return
			}
			c.AddStatus(moonICD, 60, true)
			st.moon = min(st.moon+1, 3)
		}
		s.OnShielded(func(*flat.Shield) { stack() })
		s.OnConstruct(stack)
	}
}
