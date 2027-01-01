package lauma

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Lauma, newFlat, "3ddefcea5823e5d3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 10, 10
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	st := flat.Keep(s, &struct {
		deerReady   bool
		deerSrc     int
		skillSrc    int
		moonSong    int
		moonSongSrc int
		c6Count     int
		hymn, src   [3]int
	}{deerReady: true, moonSongSrc: -1})
	var (
		deerK      = s.Key(deerStatusKey)
		a1K        = s.Key(a1Key)
		c1K        = s.Key(c1Key)
		c1ICD      = s.Key(c1IcdKey)
		c4ICD      = s.Key(c4IcdKey)
		burstK     = s.Key(burstKey)
		moonICD    = s.Key(moonSongIcdKey)
		sanctuary  = s.Key(frostgroveSanctuaryKey)
		partICD    = s.Key(frostgroveSanctuaryParticleICDKey)
		dendro     = s.Key("lauma-skill-shred-dendro")
		hydro      = s.Key("lauma-skill-shred-hydro")
		hymnK      = [3]flat.Key{paleHymnC6: s.Key(paleHymnC6Key), paleHymnMoonsong: s.Key(paleHymnMoonsongKey), paleHymnBurst: s.Key(paleHymnBurstKey)}
		errDash    = errors.New("cannot use dash in lauma spirit envoy state")
		errJump    = errors.New("jump in lauma spirit envoy state isn't implemented")
		errNoDew   = errors.New("lauma: Cannot use Skill Hold without Dew")
		dash, jump = c.Dash, c.Jump
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("lauma %v[%v]", a, k)
			}
		}
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && st.deerReady {
			return 0
		}
		return -1
	}
	c.Dash = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(deerK) {
			s.Fail(errDash)
			return flat.Anim{}
		}
		return dash(p)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(deerK) {
			s.Fail(errJump)
			return flat.Anim{}
		}
		return jump(p)
	}

	// pale hymn
	hymns := func() int { return st.hymn[paleHymnBurst] + st.hymn[paleHymnMoonsong] + st.hymn[paleHymnC6] }
	expire := flat.Fn(func(x int) {
		if i := x & 3; st.src[i] == x>>2 {
			st.hymn[i] = 0
		}
	})
	setHymn := func(i, n int) {
		st.hymn[i], st.src[i] = n, s.F
		c.AddStatus(hymnK[i], paleHymnDur, true)
		c.QueueTask(expire, s.F<<2|i, paleHymnDur)
	}
	sing := func() {
		for i := range st.hymn {
			if st.hymn[i] > 0 {
				st.hymn[i]--
				return
			}
		}
	}

	// attack
	direct := flat.Info{
		ActorIndex:       c.Index,
		AttackTag:        attacks.AttackTagDirectLunarBloom,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		UseEM:            true,
		IgnoreDefPercent: 1,
	}
	var normals, sung [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, attackHitboxes[n][0], attackHitboxes[n][1])),
		}
		sung[n] = direct
		sung[n].Abil, sung[n].Mult, sung[n].At = "Normal C6 Pale Hymn", 1.5, normals[n].At
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		ai := &normals[n]
		if cons >= 6 && hymns() > 0 {
			ai = &sung[n]
			sing()
		}
		s.QueueAttack(ai, attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 2.8, 8)),
	}
	deerTime, bleed := deerDur, 25.0/60.0*1.0
	if cons >= 1 {
		deerTime += 5 * 60
		less := 0.6
		bleed = 25.0 / 60.0 * less
	}
	deerAgain := flat.Fn(func(int) { st.deerReady = true })
	endDeer := func() {
		c.DeleteStatus(deerK)
		st.deerSrc = -1
		less := 1.0
		if asc >= 4 {
			less = 1.0 - min(0.2, c.Stat(attributes.EM)*0.0002)
		}
		s.After(deerAgain, 0, int(4*60*less))
	}
	var run flat.Fn
	run = func(src int) {
		if st.deerSrc != src {
			return
		}
		if s.Stam() < bleed {
			endDeer()
			return
		}
		s.UseStam(bleed)
		s.After(run, src, 1)
	}
	becomeDeer := flat.Fn(func(src int) {
		c.AddStatus(deerK, deerTime, true)
		run(src)
	})
	deerOver := flat.Fn(func(src int) {
		if st.deerSrc == src {
			endDeer()
		}
	})
	afterCharge := func(next action.Action) int {
		if st.deerReady && next == action.ActionCharge {
			return chargeReleaseFrame
		}
		return chargeFrames[next]
	}
	c.Charge = func(flat.Params) flat.Anim {
		if st.deerReady && !c.StatusIsActive(deerK) {
			st.deerReady = false
			st.deerSrc = s.F
			c.QueueTask(becomeDeer, s.F, deerTransformationFrame)
			c.QueueTask(deerOver, s.F, deerTransformationFrame+deerTime)
			return flat.AbilAnim(deerFrames, deerFrames[action.ActionSwap], action.ChargeAttackState)
		}
		s.QueueAttack(&aiCharge, chargeFrames[action.InvalidAction], chargeHitmark)
		a := flat.AbilAnim(chargeFrames, chargeFrames[action.ActionAttack], action.ChargeAttackState)
		a.Frames, a.Fn = nil, afterCharge
		return a
	}

	// skill
	around := s.Pattern(combat.NewCircleHit(s.Player(), s.Player().Pos(), nil, 6))
	onPlayer := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6))
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hymn of Hunting (Press)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skillPress[c.TalentSkill()],
		At:         around,
	}
	aiHold := aiPress
	aiHold.Abil, aiHold.AttackTag, aiHold.Mult = "Hymn of Eternal Rest (Hold)", attacks.AttackTagElementalArtHold, skillHold1[c.TalentSkill()]
	aiTick := aiHold
	aiTick.Abil, aiTick.Mult, aiTick.At = "Frostgrove Sanctuary", frostgroveSanctuaryAtk[c.TalentSkill()], onPlayer
	aiHoldLB, aiC6 := direct, direct
	aiHoldLB.Abil, aiHoldLB.At = "Hymn of Eternal Rest (Hold) (Lunar-Bloom)", onPlayer
	aiC6.Abil, aiC6.Mult, aiC6.At = c6SkillHitName, 1.85, around

	shred := skillResShred[c.TalentSkill()]
	weaken := func(*flat.Hit) {
		s.AddResistMod(dendro, 10*60, attributes.Dendro, -shred)
		s.AddResistMod(hydro, 10*60, attributes.Hydro, -shred)
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 3.3*60, true)
		n := 1.0
		if s.Rand.Float64() < 0.3 {
			n = 2
		}
		s.QueueParticle(n, attributes.Dendro, c.ParticleDelay)
	}
	var refund flat.CB
	if cons >= 4 {
		refund = func(*flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			c.AddEnergy(4)
			c.AddStatus(c4ICD, 5*60, true)
		}
	}
	c6Hymn := func(*flat.Hit) { setHymn(paleHymnC6, st.hymn[paleHymnC6]+2) }
	tick := flat.Fn(func(src int) {
		if src != st.skillSrc {
			return
		}
		aiTick.FlatDmg = c.Stat(attributes.EM) * frostgroveSanctuaryEM[c.TalentSkill()]
		s.QueueAttack(&aiTick, 0, 0, particle, weaken, refund)
		if cons >= 6 && st.c6Count < 8 {
			st.c6Count++
			s.QueueAttack(&aiC6, 16, 16, c6Hymn)
		}
	})
	songOver := flat.Fn(func(src int) {
		if st.moonSongSrc == src {
			st.moonSong = 0
		}
	})
	moonHymn := func(n int) {
		setHymn(paleHymnMoonsong, n*6)
		c.AddStatus(moonICD, c.StatusDuration(burstK), true)
		st.moonSong, st.moonSongSrc = 0, -1
	}
	rest := flat.Fn(func(int) {
		n := min(s.Dew(), 3)
		s.ConsumeDew(n)
		aiHoldLB.Mult = skillHold2[c.TalentSkill()] * float64(n)
		switch {
		case n <= 0:
		case c.StatusIsActive(burstK) && !c.StatusIsActive(moonICD):
			moonHymn(n)
		default:
			st.moonSong, st.moonSongSrc = n, s.F
			c.QueueTask(songOver, s.F, 15*60)
		}
		s.QueueAttack(&aiHoldLB, skillHoldHitmark-skillConsumeDew, skillHoldHitmark-skillConsumeDew, weaken)
	})
	c.Skill = func(p flat.Params) flat.Anim {
		c.AddStatus(c1K, 20*60, true)
		c.AddStatus(a1K, 20*60, true)
		if cons >= 6 {
			c.DeleteStatus(hymnK[paleHymnC6])
			st.hymn[paleHymnC6], st.src[paleHymnC6] = 0, 0
			st.c6Count = 0
		}
		c.AddStatus(sanctuary, 15*60, true)
		st.skillSrc = s.F
		for i := range skillTicks {
			c.QueueTask(tick, s.F, skillFirstTickDelay+frostgroveSanctuaryInterval*i)
		}
		fr := skillFrames[0]
		if p["hold"] == 0 {
			s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark, weaken)
		} else {
			if s.Dew() <= 0 {
				s.Fail(errNoDew)
				return flat.Anim{}
			}
			fr = skillFrames[1]
			s.QueueAttack(&aiHold, skillHoldHitmark, skillHoldHitmark, weaken)
			c.QueueTask(rest, 0, skillConsumeDew)
		}
		c.SetCDWithDelay(action.ActionSkill, 12*60, 13)
		return flat.AbilAnim(fr, fr[action.ActionSwap], action.SkillState)
	}

	// burst
	hymn := flat.Fn(func(int) {
		setHymn(paleHymnBurst, 18)
		c.AddStatus(burstK, paleHymnDur, true)
		if st.moonSong > 0 && !c.StatusIsActive(moonICD) {
			moonHymn(st.moonSong)
		}
		if cons >= 1 {
			c.AddStatus(c1K, 20*60, true)
		}
	})
	afterBurst := func(next action.Action) int {
		if st.deerReady && next == action.ActionCharge {
			return burstDeerFrame
		}
		return burstFrames[next]
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.DeleteStatus(burstK)
		c.DeleteStatus(moonICD)
		s.After(hymn, 0, paleHymnGainFrame)
		c.ConsumeEnergy(8)
		c.SetCD(action.ActionBurst, paleHymnDur)
		a := flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
		a.Frames, a.Fn = nil, afterBurst
		return a
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectLunarBloom {
				h.BaseDmgBonus += min(c.Stat(attributes.EM)*0.000175, 0.14)
			}
		})
		switch {
		case asc < 1:
		case full:
			k := s.Key("lauma-a1-ascendant")
			for _, x := range s.Chars {
				x.AddAttackMod(k, -1, false, func(h *flat.Hit) {
					if h.AttackTag == attacks.AttackTagDirectLunarBloom {
						h.Stats[attributes.CR] += 0.1
						h.Stats[attributes.CD] += 0.2
					}
				})
			}
		default:
			s.OnEnemyHit(func(h *flat.Hit) {
				if !c.StatusIsActive(a1K) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
					h.Stats[attributes.CR] += 0.15
					h.Stats[attributes.CD] = 1
				}
			})
		}
		if asc >= 4 { // gcsim asks for the EM once
			bonus := min(0.004*c.Stat(attributes.EM), 0.32)
			c.AddAttackMod(s.Key("lauma-a4"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
					h.Stats[attributes.DmgP] += bonus
				}
			})
		}
		if cons >= 1 {
			amounts := flat.Keep(s, &flat.Slots{})
			heal := flat.Fn(func(i int) { s.Heal(c.Index, s.Active(), amounts.Get(i), c.Stat(attributes.Heal)) })
			s.OnReact(func(*flat.Hit) {
				if !c.StatusIsActive(c1K) || c.StatusIsActive(c1ICD) {
					return
				}
				c.AddStatus(c1ICD, 1.9*60, true)
				s.After(heal, amounts.Put(5.0*c.Stat(attributes.EM)), c1HitMark)
			}, flat.LunarBloom)
		}
		if cons >= 2 && full {
			k := s.Key("lauma-c2-lunarbloom-buff")
			for _, x := range s.Chars {
				x.AddReactBonusMod(k, -1, false, func(ai *flat.Info) float64 {
					if ai.AttackTag == attacks.AttackTagDirectLunarBloom {
						return 0.4
					}
					return 0
				})
			}
		}
		if cons >= 6 && full {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectLunarBloom {
					h.Elevation += c6ElevationBonus
				}
			})
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if hymns() <= 0 {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
				em := c.Stat(attributes.EM)
				h.FlatDmg += em * bloomDmgIncrease[c.TalentBurst()]
				if cons >= 2 {
					h.FlatDmg += em * 5
				}
			case attacks.AttackTagDirectLunarBloom:
				em := c.Stat(attributes.EM)
				h.FlatDmg += em * lunarBloomDmgIncrease[c.TalentBurst()]
				if cons >= 2 {
					h.FlatDmg += em * 4
				}
			default:
				return
			}
			if h.Abil != c6SkillHitName {
				sing()
			}
		})
		s.OnExec(func(_ int, a action.Action) {
			if c.StatusIsActive(deerK) && s.Active() == c.Index && a != action.ActionJump && a != action.ActionWalk {
				endDeer()
			}
		})
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatusIsActive(deerK) {
				endDeer()
			}
		})
	}
}
