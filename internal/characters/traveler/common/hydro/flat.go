package hydro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 80
	c.Flies = true // gcsim has no plunge of theirs
	common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a4    float64
		casts int
		drops [2]int // that a cast has made
	}{})
	var (
		partICD  = s.Key(particleICDKey)
		thornICD = s.Key(spiritbreathThornICDKey)
		loseICD  = s.Key(skillLosingHPICDKey)
		a1ICD    = s.Key(a1ICDKey)
		c4ICD    = s.Key(c4ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && (k == "hold" || k == "hold_ticks" || k == "travel" && v >= 0):
			case a == action.ActionDash && k == "pickup_droplets":
			default:
				flat.Refuse("travelerhydro %v[%v=%v]", a, k, v)
			}
		}
	}

	moves := common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	}
	common.FlatTraveler(s, c, gender, moves)

	// droplets
	everywhere := func(info.Point) bool { return true }
	usual := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		if n := p["pickup_droplets"]; asc >= 1 && n > 0 {
			var buf [3 * flat.MaxDroplets]int
			at := s.Droplets(buf[:0], everywhere)
			for j, i := range at {
				if n == 0 {
					break
				}
				if j > 0 && at[j-1] == i {
					continue
				}
				n--
				s.TakeDroplet(i)
				s.Heal(c.Index, c.Index, c.MaxHP()*0.07, c.Stat(attributes.Heal))
				if cons >= 1 {
					c.AddEnergy(2)
				}
				if cons >= 6 {
					low := c
					for _, x := range s.Chars {
						if x.HPRatio() < low.HPRatio() {
							low = x
						}
					}
					s.Heal(c.Index, low.Index, low.MaxHP()*0.06, c.Stat(attributes.Heal))
				}
			}
		}
		return usual(p)
	}
	var onA1 [2]flat.CB
	if asc >= 1 {
		for i := range onA1 {
			onA1[i] = func(*flat.Hit) {
				if st.drops[i] >= 4 || c.StatusIsActive(a1ICD) {
					return
				}
				st.drops[i]++
				s.AddDroplet(info.GadgetTypSourcewaterDropletHydroTrav, info.Point{Y: 3.5}, 0.3, 3)
				c.AddStatus(a1ICD, 60, true)
			}
		}
	}

	// constellation 4
	aegis := func() {
		if x := s.ShieldOf(shield.TravelerHydroC4); x != nil {
			x.HP = 0.1 * c.MaxHP()
			return
		}
		s.AddShield(flat.Shield{Type: shield.TravelerHydroC4, Owner: c.Index, Target: c.Index, Ele: attributes.Hydro, HP: 0.1 * c.MaxHP(), Expires: s.F + 15*60})
	}
	var onC4 flat.CB
	var ended func(action.AnimationState)
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			aegis()
			c.AddStatus(c4ICD, 2*60, true)
		}
		ended = func(action.AnimationState) {
			if x := s.ShieldOf(shield.TravelerHydroC4); x != nil {
				x.Expires = s.F + 1
			}
		}
	}

	// skill
	lvl := c.TalentSkill()
	aiSurge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Torrent Surge",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       skillPress[lvl],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 1.2, 15)),
	}
	aiThorn := aiSurge
	aiThorn.Abil, aiThorn.StrikeType = "Spiritbreath Thorn", attacks.StrikeTypePierce
	aiThorn.Durability, aiThorn.Mult, aiThorn.CanBeDefenseHalted = 0, spiritbreathThorn[lvl], true
	aiDrop := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dewdrop (Hold)",
		AttackTag:  attacks.AttackTagElementalArtHold,
		ICDTag:     attacks.ICDTagTravelerDewdrop,
		ICDGroup:   attacks.ICDGroupTravelerDewdrop,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       skillDewdrop[lvl],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.4}, 0.3, 1.3)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		n := 3.0
		if s.Rand.Float64() < 0.33 {
			n = 4
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	surge := flat.Fn(func(int) {
		ai := aiSurge
		ai.FlatDmg = st.a4
		s.QueueAttack(&ai, 0, 0, particle)
	})
	torrent := func(hitmark, thorn int) {
		st.a4 = 0
		s.After(surge, 0, hitmark)
		if !c.StatusIsActive(thornICD) {
			s.QueueAttack(&aiThorn, thorn, thorn)
			c.AddStatus(thornICD, 9*60, true)
		}
	}
	dewdrop := flat.Fn(func(arg int) {
		cast, travel := arg&1, arg>>1
		ai := aiDrop
		if !c.StatusIsActive(loseICD) && c.HPRatio() > 0.5 {
			ai.FlatDmg = dewdropBonus[lvl] * c.MaxHP()
			drain := 0.04 * c.MaxHP()
			s.Drain(c.Index, drain)
			if asc >= 4 {
				st.a4 = min(st.a4+drain*0.45, 5000)
			}
			c.AddStatus(loseICD, 0.9*60, true)
		}
		s.QueueAttack(&ai, travel, travel+1, onA1[cast], onC4)
	})
	press := func(hitmark, thorn, cdStart, canQueue int, fr []int) flat.Anim {
		torrent(hitmark, thorn)
		c.SetCDWithDelay(action.ActionSkill, 10*60, cdStart)
		if cons >= 4 {
			aegis()
		}
		a := flat.AbilAnim(fr, canQueue, action.SkillState)
		a.OnRemoved = ended
		return a
	}
	var holdFrames [23][]int
	for n := 1; n < len(holdFrames); n++ {
		for _, f := range skillShortHoldFrames[gender] {
			holdFrames[n] = append(holdFrames[n], f+15*(n-1))
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		hold := p["hold"] == 1
		n, ok := p["hold_ticks"]
		if hold && !ok {
			n = 22
		} else if n > 0 {
			hold = true
		}
		n = min(max(n, 0), 22)
		travel, ok := p["travel"]
		if !ok {
			travel = 6
		}
		if !hold {
			return press(skillPressHitmarks[gender], skillPressSpiritThornHitmark, skillPressCdStart, skillPressCanQueueAfter[gender], skillPressFrames[gender])
		}
		if n == 0 {
			return press(skillShortHold0TicksTorrentSurgeHitmark, skillShortHold0TicksSpiritbreathThornHitmark, skillShortHold0TicksCdStart,
				skillShortHold0TicksCanQueueAfter[gender], skillShortHold0TicksFrames[gender])
		}
		if cons >= 4 {
			aegis()
		}
		st.casts++
		cast := st.casts & 1
		st.drops[cast] = 0
		for i := range n {
			c.QueueTask(dewdrop, cast|travel<<1, skillShortHoldFirstDewdropRelease+15*i)
		}
		extend := 15 * (n - 1)
		torrent(skillShortHoldTorrentSurgeHitmark+extend, skillShortHoldSpiritbreathThornHitmark+extend)
		c.SetCDWithDelay(action.ActionSkill, 10*60, skillShortHoldCdStart+extend)
		a := flat.AbilAnim(holdFrames[n], skillShortHoldCanQueueAfter[gender]+extend, action.SkillState)
		a.OnRemoved = ended
		return a
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Rising Waters",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupTravelerBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       burstDot[c.TalentBurst()],
	}
	ticks, speed := 8, 1.5
	if cons >= 2 {
		ticks, speed = 14, 1.05
	}
	bubbles := make([]flat.Info, ticks)
	for i := range bubbles {
		pos := info.CalcOffsetPoint(s.Player().Pos().Add(info.Point{X: 0.5, Y: 0.5}), info.Point{Y: speed * float64(i)}, s.Player().Direction())
		bubbles[i] = aiBurst
		bubbles[i].At = s.Pattern(combat.NewCircleHit(s.Player(), pos, nil, 0.15))
	}
	c.Burst = func(flat.Params) flat.Anim {
		var snap attributes.Stats
		c.Snapshot(&aiBurst, &snap)
		for i := range bubbles {
			s.QueueAttackWithSnap(&bubbles[i], &snap, c.Base.Level, burstFirstHitmark[gender]+30*i)
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(consumeEnergyFrame[gender])
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionSwap], action.BurstState)
	}
	return nil
}
