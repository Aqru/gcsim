package pyro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 70
	common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ src, c2 int }{})
	ns := c.NewNightsoul()
	ns.Max = 80
	var (
		partICD    = s.Key(particleICDKey)
		scorch     = s.Key(scoringThresholdKey)
		scorchICD  = s.Key(scorchingThresholdICDKey)
		a4ICD      = s.Key(a4OnReactICD)
		c1Key      = s.Key(c1AttackModKey)
		c2Key      = s.Key(c2StatusKey)
		c4Key      = s.Key("travelerpyro-c4")
		c6Key      = s.Key(c6AttackModKey)
		withPyro   = []flat.React{flat.Burning, flat.OtherBurning, flat.Vaporize, flat.Melt, flat.Overload, flat.Burgeon, flat.SwirlPyro, flat.CrystallizePyro}
		onReaction = func(f func(*flat.Hit)) {
			s.OnReact(f, withPyro...)
			s.OnReact(func(h *flat.Hit) {
				if s.OtherSwirled() == attributes.Pyro {
					f(h)
				}
			}, flat.OtherSwirl)
		}
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "hold" || v != 0 && v != 1 {
				flat.Refuse("travelerpyro %v[%v=%v]", a, k, v)
			}
		}
	}
	c6 := func(ai *flat.Info) bool {
		if cons < 6 || !ns.HasBlessing() {
			return false
		}
		ai.Element = attributes.Pyro
		ai.IgnoreInfusion = true
		ai.ExtraTag = attacks.AttackTagNightsoul
		return true
	}

	moves := common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	}
	moves.OnAttack = func(ai *flat.Info) { c6(ai) }
	moves.OnCharge = func(hits *[2]flat.Info) flat.CB {
		for i := range hits {
			if c6(&hits[i]) && gender == 1 {
				hits[i].ICDTag = attacks.ICDTagTravelerEnhancedCA
			}
		}
		return nil
	}
	common.FlatTraveler(s, c, gender, moves)

	// the plunge under the burst of Xianyun; Aether has none
	c.Flies = true
	if gender == 1 {
		level := c.TalentAttack()
		low, high := lowPlungeFrames[gender], highPlungeFrames[gender]
		c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
			Low:     flat.Fall{Frames: low, Hitmark: lowPlungeHitmark, CanQueue: low[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
			High:    flat.Fall{Frames: high, Hitmark: highPlungeHitmark, CanQueue: high[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
			Touch:   collision[level],
			TouchAt: collisionHitmark,
			TouchY:  1,
			Change: func(ai *flat.Info) flat.CB {
				if ai.Durability > 0 {
					c6(ai)
				}
				return nil
			},
		})
	}

	// nightsoul's blessing
	exit := func() {
		c.DeleteStatus(scorch)
		ns.ExitBlessing()
		ns.Clear()
		st.src = -1
	}
	ns.Exit = exit
	var reduce flat.Fn
	reduce = func(src int) {
		if st.src != src || !ns.HasBlessing() {
			return
		}
		ns.Consume(nightsoulReduceVal)
		if ns.Points() <= 0.00001 && ns.HasBlessing() {
			exit()
		}
		c.QueueTask(reduce, src, nightsoulReduceDelay)
	}
	enter := flat.Fn(func(src int) {
		if src == 0 { // of a hold: this frame
			src = s.F
		}
		points := 42.0
		if !ns.HasBlessing() {
			points += ns.Points()
		}
		st.src = src
		ns.Enter(points, 12*60)
		c.QueueTask(reduce, src, nightsoulReduceDelay)
	})

	// skill
	lvl := c.TalentSkill()
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, int(2.9*60), true)
		s.QueueParticle(1, attributes.Pyro, c.ParticleDelay)
	}
	around := func(r float64) *flat.Pattern { return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, r)) }
	aiBlaze := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Blazing Threshold DMG",
		AttackTag:  attacks.AttackTagElementalArt,
		ExtraTag:   attacks.AttackTagNightsoul,
		ICDTag:     attacks.ICDTagTravelerBlazingThreshold,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       blazingThreshold[lvl],
		At:         around(0.5),
	}
	aiScorch := aiBlaze
	aiScorch.Abil, aiScorch.ICDTag, aiScorch.Mult = "Scorching Threshold", attacks.ICDTagTravelerScorchingThreshold, scorchingThreshold[lvl]
	aiScorch.At = around(1.5)
	aiHold := aiBlaze
	aiHold.Abil, aiHold.ICDTag, aiHold.Mult = "Flowfire Blade (Hold DMG)", attacks.ICDTagTravelerHoldDMG, holdDMG[lvl]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.0))
	wideBlaze, wideScorch := around(3), around(4)
	wide := func() bool { return asc >= 1 && ns.Points() >= 20 }
	var blaze flat.Fn
	blaze = func(src int) {
		if src != st.src || !ns.HasBlessing() {
			return
		}
		ai := aiBlaze
		if wide() {
			ai.At = wideBlaze
		}
		s.QueueAttack(&ai, 0, 0, particle)
		c.QueueTask(blaze, src, blazingThresholdInterval)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if cons >= 2 {
			c.AddStatus(c2Key, 12*60, true)
			st.c2 = 0
		}
		if p["hold"] == 0 {
			src := s.F + enterNightsoulDelay
			c.QueueTask(enter, src, enterNightsoulDelay)
			c.SetCDWithDelay(action.ActionSkill, 18*60, tapCdStart)
			c.QueueTask(blaze, src, skillTapHitmark)
			c.DeleteStatus(scorch)
			return flat.AbilAnim(skillFrames[gender], skillFrames[gender][action.ActionDash], action.SkillState)
		}
		c.QueueTask(enter, 0, 48)
		c.SetCDWithDelay(action.ActionSkill, 18*60, holdCdStart)
		s.QueueAttack(&aiHold, skillHoldHitmark, skillHoldHitmark)
		c.AddStatus(scorch, -1, false)
		return flat.AbilAnim(skillHoldFrames[gender], skillHoldFrames[gender][action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Plains Scorcher",
		AttackTag:  attacks.AttackTagElementalBurst,
		ExtraTag:   attacks.AttackTagNightsoul,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4.5)),
	}
	var gain flat.Fn
	gain = func(n int) {
		ns.Generate(7)
		if n < 3 {
			c.QueueTask(gain, n+1, nightsoulGainDelays[n+1])
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(19)
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: c4Key, Dur: 9 * 60, Hitlag: true, Stat: attributes.PyroP, Val: 0.2})
		}
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.QueueTask(gain, 0, nightsoulGainDelays[0])
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if c.StatusIsActive(scorchICD) || !c.StatusIsActive(scorch) || h.AttackTag == attacks.AttackTagBurningDamage ||
				h.AttackTag == attacks.AttackTagSwirlHydro || h.Dmg == 0 {
				return
			}
			ai := aiScorch
			if wide() {
				ai.At = wideScorch
			}
			s.QueueAttack(&ai, scorchingThresholdHitmarkDelay, scorchingThresholdHitmarkDelay, particle)
			c.AddStatus(scorchICD, scorchingThresholdICD, true)
		})
		if asc >= 4 {
			onReaction(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() || !ns.HasBlessing() || c.StatusIsActive(a4ICD) {
					return
				}
				c.AddStatus(a4ICD, 12*60, true)
				c.AddEnergy(5)
			})
			s.OnNightsoulBurst(func(*flat.Hit) { c.AddEnergy(4) })
		}
		if cons >= 1 {
			for _, x := range s.Chars {
				x.AddAttackMod(c1Key, -1, false, func(h *flat.Hit) {
					if s.Active() != x.Index || !ns.HasBlessing() {
						return
					}
					v := 0.06
					if x.Blessed() {
						v += 0.09
					}
					h.Stats[attributes.DmgP] += v
				})
			}
		}
		if cons >= 2 {
			onReaction(func(*flat.Hit) {
				if c.StatusIsActive(c2Key) && st.c2 < 2 {
					st.c2++
					ns.Generate(14)
				}
			})
		}
		if cons >= 6 {
			c.AddAttackMod(c6Key, -1, false, func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
					if h.ExtraTag == attacks.AttackTagNightsoul {
						h.Stats[attributes.CD] += 0.4
					}
				}
			})
		}
	}
}
