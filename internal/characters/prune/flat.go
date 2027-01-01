package prune

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Prune, newFlat, "6feccdbc364a030d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 23, 9
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		ele    attributes.Element // of the second press of the skill
		burst  int
		a4, c2 float64 // what the buffs give now
		c6     int     // number of the last window of C6
	}{})
	var (
		recastK  = s.Key(skillRecastWindowKey)
		partICD  = s.Key(particleICDKey)
		skillICD = s.Key(skillSwirlCheckICDKey)
		burstK   = s.Key(burstKey)
		a1ICD    = s.Key(a1SwirlCheckICDKey)
		rally    = s.Key(a4Key)
		c1ICD    = s.Key(c1ICDKey)
		c4ICD    = s.Key(c4ICDKey)
		window   = s.Key(c6WindowKey)
		c6Active = s.Key(c6ActiveBuffKey)
	)
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(recastK) }
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && c.NormalCounter == 0 {
			return player.ErrInvalidChargeAction
		}
		return nil
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           attackPoiseDmg[n],
			Element:            attributes.Anemo,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.03 * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), attackOffset[n], attackRadius[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           120,
		Element:            attributes.Anemo,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.03 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 3, 3.5)),
	}
	const windup = 10
	quick := make([]int, len(chargeFrames))
	for i, f := range chargeFrames {
		quick[i] = f - windup
	}
	c.Charge = func(flat.Params) flat.Anim {
		fr, m := quick, chargeHitmark-windup
		if x := s.State(); x == action.Idle || x == action.SwapState {
			fr, m = chargeFrames, chargeHitmark
		}
		s.QueueAttack(&aiCharge, m, m)
		return flat.Anim{Frames: fr, Length: chargeFrames[action.InvalidAction], CanQueue: m, State: action.ChargeAttackState}
	}

	// what the hammers do when they hit
	raise := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
			attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += st.a4
		}
	}
	var a4, c1, c2, c4 flat.CB
	if asc >= 4 {
		a4 = func(*flat.Hit) {
			st.a4 = min(max(c.NonExtraAtk()-2000, 0)*0.00025, 0.5)
			for _, x := range s.Chars {
				if x != c {
					x.AddAttackMod(rally, 5*60, true, raise)
				}
			}
		}
	}
	if cons >= 1 {
		c1 = func(*flat.Hit) {
			if c.StatusIsActive(c1ICD) {
				return
			}
			c.AddStatus(c1ICD, 1.8*60, false)
			c.AddEnergy(2)
		}
	}
	if cons >= 2 {
		c2 = func(*flat.Hit) {
			if c.StatusIsActive(burstK) {
				st.c2 = min(st.c2+0.05, 0.40)
			}
		}
	}
	if cons >= 4 {
		aiC4 := flat.Info{
			ActorIndex: c.Index,
			Abil:       "Banehunter Oathhammer Ricochet (C4)",
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   15,
			Mult:       0.8,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5)),
		}
		// as in gcsim the snapshot has the attack mods of the first hit, and they count once more
		c4 = func(h *flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			c.AddStatus(c4ICD, 6, false)
			ai := aiC4
			ai.AttackTag, ai.Element = h.AttackTag, h.Element
			s.QueueAttackWithSnap(&ai, &h.Stats, h.Lvl, 63, a4, c1, c2)
		}
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Ring-A-Ding-Ding! Hexhunter Chime DMG",
		AttackTag:        attacks.AttackTagElementalArt,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		Durability:       25,
		Mult:             skill[c.TalentSkill()],
		HitlagFactor:     0.05,
		HitlagHaltFrames: 0.02 * 60,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.4}, 2.5)),
	}
	aiConvert := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Clang Clang! Witch-tribution Comes! DMG",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           75,
		Durability:         25,
		Mult:               skillConvert[c.TalentSkill()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.05 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 2.5)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, false)
		s.QueueParticle(5, attributes.Anemo, c.ParticleDelay)
	}
	after := func(next action.Action) int {
		if next == action.ActionSkill && c.StatusIsActive(recastK) {
			return 28
		}
		return skillFrames[next]
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(recastK) {
			ai := aiConvert
			ai.Element = st.ele
			s.QueueAttack(&ai, 30, 30, a4, c1, c2, c4)
			c.DeleteStatus(recastK)
			return flat.AbilAnim(skillConvertFrames, skillConvertFrames[action.ActionSwap], action.SkillState)
		}
		s.QueueAttack(&aiSkill, 26, 26, particle)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 25)
		return flat.Anim{Fn: after, Length: skillFrames[action.InvalidAction], CanQueue: skillFrames[action.ActionSwap], State: action.SkillState}
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "The Bell Tolls! The Hunt Is On!",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5)),
	}
	aiBell := aiBurst
	aiBell.Abil, aiBell.Mult = "Witchlure Bell", burstDot[c.TalentBurst()]
	aiBell.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.6))
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	var bell flat.Fn
	bell = func(src int) {
		if src != st.burst || !c.StatusIsActive(burstK) || !near {
			return
		}
		s.QueueAttack(&aiBell, 0, 0, c2)
		s.After(bell, src, 117)
	}
	const late = 57
	length := 813 - late
	if cons >= 6 {
		length += 4 * 60
	}
	c2Buff := flat.StatMod{Key: s.Key("prune-c2"), Dur: length, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 { return st.c2 }}
	begin := flat.Fn(func(int) {
		c.AddStatus(burstK, length, false)
		if cons >= 2 {
			st.c2 = 0.10
			c.AddStatMod(c2Buff)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, 34, 34)
		c.QueueTask(begin, 0, late)
		st.burst = s.F
		s.After(bell, s.F, 137)
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(18)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	swirls := []struct {
		of  flat.React
		ele attributes.Element
	}{
		{flat.SwirlCryo, attributes.Cryo}, {flat.SwirlElectro, attributes.Electro}, {flat.SwirlHydro, attributes.Hydro}, {flat.SwirlPyro, attributes.Pyro},
		{flat.StellarSwirl, attributes.Cryo},
	}
	s.OnReady(func() { // gcsim listens only after the first skill: behind everybody else
		for _, x := range swirls {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || h.Abil != aiSkill.Abil || c.StatusIsActive(skillICD) {
					return
				}
				c.AddStatus(skillICD, 0.2*60, false)
				st.ele = x.ele
				c.AddStatus(recastK, 364, true)
			}, x.of)
		}
	})

	return func() {
		if asc >= 1 {
			aiA1 := flat.Info{
				ActorIndex: c.Index,
				Abil:       "Banehunter Oathhammer (A1)",
				AttackTag:  attacks.AttackTagElementalBurst,
				StrikeType: attacks.StrikeTypeBlunt,
				PoiseDMG:   20,
				Mult:       1.5,
				At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.3)),
			}
			for _, x := range swirls {
				s.OnReact(func(h *flat.Hit) {
					if h.ActorIndex != c.Index || h.Abil != aiBell.Abil || c.StatusIsActive(a1ICD) {
						return
					}
					c.AddStatus(a1ICD, 1.2*60, false)
					ai := aiA1
					ai.Element = x.ele
					s.QueueAttack(&ai, 45, 45, a4, c1, c4, c2)
				}, x.of)
			}
		}
		if c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2 {
			own := flat.StatMod{Key: s.Key("prune-hex-self-buff"), Dur: 5 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.60}
			team := flat.StatMod{Key: s.Key("prune-hex-team-buff"), Dur: 5 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.30}
			for _, r := range flat.EnemyReaction {
				swirl := false
				for _, x := range swirls {
					swirl = swirl || x.of == r
				}
				s.OnReact(func(h *flat.Hit) {
					x := s.Chars[h.ActorIndex]
					if !x.Ref.IsHexerei || !x.AttackModIsActive(rally) {
						return
					}
					c.AddStatMod(own)
					if swirl {
						x.AddStatMod(team)
					}
				}, r)
			}
		}
		if cons >= 6 {
			own := flat.StatMod{Key: s.Key("prune-c6-self-buff"), Dur: (5 + 0.5) * 60, Hitlag: true, Stat: attributes.ATK, Val: 350}
			active := flat.StatMod{Key: c6Active, Dur: -1, Stat: attributes.ATK, Val: 350}
			var look flat.Fn
			look = func(src int) {
				if src != st.c6 {
					return
				}
				on := c.StatusIsActive(window)
				for i, x := range s.Chars {
					if x != c && i == s.Active() && on && x.AttackModIsActive(rally) {
						x.AddStatMod(active)
					} else {
						x.DeleteStatMod(c6Active)
					}
				}
				if on {
					s.After(look, src, 30)
				}
			}
			s.OnReact(func(h *flat.Hit) {
				if !s.Chars[h.ActorIndex].AttackModIsActive(rally) {
					return
				}
				c.AddStatMod(own)
				c.AddStatus(window, (5+0.5)*60, true)
				st.c6++
				look(st.c6)
			}, flat.EnemyReaction...)
		}
	}
}
