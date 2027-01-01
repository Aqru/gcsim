package anastasya

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Anastasya, newFlat, "71cd6286376b89ef") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 50
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 17
	cons, asc := c.Cons, c.Base.Ascension
	s.StellarReactions(true, true)
	st := flat.Keep(s, &struct {
		skillSrc     int
		seal         sealSession
		triumphReady bool
		shared       [info.MaxChars]bool // whose accolades are shared
		c6Override   bool
	}{})
	seal := &st.seal
	var (
		tapK      = s.Key(skillTapKey)
		holdK     = s.Key(skillHoldKey)
		partICD   = s.Key(skillParticleICDKey)
		burstK    = s.Key(burstLoveKey)
		freezeK   = s.Key(burstLoveFreezeKey)
		hitICD    = s.Key(loveHitICDKey)
		a1K       = s.Key(a1Key)
		a1Sealed  = s.Key(a1SealedKey)
		c2Love    = s.Key(c2LoveKey)
		c2Honor   = s.Key(c2HonorKey)
		c6ICD     = s.Key(c6ICDKey)
		c6LoveRdy = s.Key(c6LoveReadyKey)
		c6HonRdy  = s.Key(c6HonorReadyKey)
		c6Love    = s.Key(c6LoveKey)
		c6Honor   = s.Key(c6HonorKey)
		field     = s.PolestarField()
		swirl     = s.RadianceSwirl()
	)
	radiance := func() radianceState {
		if c.StatusIsActive(field) {
			return radianceStellarConduct
		}
		if c.StatusIsActive(swirl) {
			return radianceStellarSwirl
		}
		return radianceNone
	}
	inHonor := func() bool { return c.StatusIsActive(holdK) }
	// what an attack becomes in every state of radiance; the first one stays as it is
	forms := func(ai flat.Info, ssc, ssw float64) (r [3]flat.Info) {
		for i := range r {
			r[i] = ai
			if i != int(radianceNone) {
				r[i].ICDTag, r[i].ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
				r[i].Durability = 0
				r[i].IgnoreDefPercent = 1
			}
		}
		x, y := &r[radianceStellarConduct], &r[radianceStellarSwirl]
		x.Abil, x.AttackTag, x.Mult = ai.Abil+stellarConductText, attacks.AttackTagDirectStellarConduct, ssc
		y.Abil, y.AttackTag, y.Mult = ai.Abil+stellarSwirlText, attacks.AttackTagDirectStellarSwirl, ssw
		return r
	}
	// the same for one that is stellar-conduct without radiance
	stellar := func(abil string, ssc, ssw float64, at *flat.Pattern) [3]flat.Info {
		r := forms(flat.Info{ActorIndex: c.Index, Abil: abil, StrikeType: attacks.StrikeTypeDefault, Element: attributes.Cryo, At: at}, ssc, ssw)
		r[radianceNone] = r[radianceStellarConduct]
		return r
	}
	c2Mult := func() float64 {
		if cons >= 2 && c.StatusIsActive(c2Honor) {
			return 0.3
		}
		return 0
	}

	// seal
	unseal := func(x *flat.Char) {
		if !st.shared[x.Index] {
			return
		}
		st.shared[x.Index] = false
		x.Sealed = false
		x.SealBreaker = nil
		if asc >= 1 {
			x.AddStatus(a1Sealed, accoladeAfterSeal, true)
		}
	}
	endSeal := func() {
		if seal.active {
			seal.active = false
			for _, x := range s.Chars {
				unseal(x)
			}
		}
	}
	endHonor := func() {
		endSeal()
		c.DeleteStatus(holdK)
		c.DeleteStatus(c6HonRdy)
	}
	var breakers [info.MaxChars]flat.Params
	for i := range breakers {
		breakers[i] = flat.Params{"unseal": i + 1}
	}
	addPoints := func(n float64) {
		most := float64(loveUnsealMax)
		if seal.blessing == honor {
			most = honorUnsealMax
		}
		if !seal.active || seal.points >= most {
			return
		}
		seal.points = min(seal.points+n, most)
		if seal.points < most {
			return
		}
		if seal.blessing == love {
			st.triumphReady = true
			c.Sealed = false
			return
		}
		for i, x := range s.Chars {
			if x.Sealed {
				x.SealBreaker = breakers[i]
			}
		}
	}
	var tick, window flat.Fn
	tick = func(src int) {
		if seal.src != src || !seal.active {
			return
		}
		if seal.blessing == honor {
			c.ExtendStatus(holdK, unsealTick)
		}
		addPoints(unsealPerTick)
		s.After(tick, src, unsealTick)
	}
	window = func(src int) {
		if seal.src == src && seal.active {
			seal.windowPoints = 0
			s.After(window, src, loveHitWindow)
		}
	}
	graceOver := flat.Fn(func(src int) {
		if seal.src == src {
			st.triumphReady = false
		}
	})
	sealOver := flat.Fn(func(src int) {
		if seal.src != src || !seal.active {
			return
		}
		endSeal()
		if st.triumphReady {
			s.After(graceOver, src, loveTriumphGrace)
		}
	})
	startSeal := func(b blessingState) {
		endSeal()
		st.triumphReady = false
		*seal = sealSession{src: s.F, active: true, blessing: b}
		dur := loveSealDur
		if b == honor {
			dur = honorSealDur
			for i, x := range s.Chars {
				if i != c.Index {
					x.Sealed = true
					x.SealBreaker = nil
					st.shared[i] = true
				}
			}
			s.After(tick, s.F, unsealTick)
		}
		c.QueueTask(sealOver, s.F, dur)
	}

	errAim := errors.New("cannot use aim in honor blessing")
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionAttack && k == "travel":
			case a == action.ActionAim && (k == "travel" || k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			case a == action.ActionSkill && (k == "hold" || k == "unseal"):
			default:
				flat.Refuse("anastasya %v[%v=%v]", a, k, v)
			}
		}
	}
	c6Ready := func() bool { return inHonor() && c.StatusIsActive(c6HonRdy) }
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c6Ready() }
	canUnseal := func(n int) bool {
		return n >= 1 && n <= len(s.Chars) && n-1 != c.Index && s.Chars[n-1].Sealed
	}
	c.ReadyWith = func(a action.Action, p flat.Params) (ready, known bool) {
		if n := p["unseal"]; a == action.ActionSkill && n > 0 {
			return !canUnseal(n) || !inHonor() || s.Chars[n-1].SealBreaker != nil, true
		}
		return false, false
	}

	// attack
	arrow := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	honorArea := func(n, hit int) *flat.Pattern {
		switch {
		case n == 0:
			return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 6.5, 4))
		case n == 1:
			return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{X: 1}, 3.8))
		case n == 2:
			return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{X: 0.5}, 5.5, 7.5))
		case n == 3 && hit < 2:
			return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{X: 1.5}, 4))
		case n == 3:
			return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 7.5, 10))
		}
		return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 11, 6))
	}
	var normals [normalHitNum]flat.Info
	var honors [normalHitNum][][3]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Mult:       attack[n][c.TalentAttack()],
			Durability: 25,
			At:         arrow,
		}
		x := normals[n]
		x.ICDTag, x.ICDGroup = attacks.ICDTagAnastasyaHonorNA, attacks.ICDGroupAnastasyaHonorNA
		x.Element = attributes.Cryo
		x.Mult = skillAttack[n][c.TalentSkill()]
		x.HitlagFactor = 0.01
		x.HitlagHaltFrames = attackHonorHitHaltTime[n] * 60
		x.IsDeployable = n == 4
		for i := range attackHonorHitmarks[n] {
			x.At = honorArea(n, i)
			honors[n] = append(honors[n], forms(x, skillAttackSSC[n][c.TalentSkill()], skillAttackSSw[n][c.TalentSkill()]))
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		var a flat.Anim
		if inHonor() {
			marks := attackHonorHitmarks[n]
			for i, m := range marks {
				r := radianceNone
				if i == len(marks)-1 {
					r = radiance()
				}
				ai := honors[n][i][r]
				ai.Mult *= 1 + c2Mult()
				s.QueueAttack(&ai, m, m)
			}
			if seal.active && seal.blessing == honor {
				addPoints([...]float64{10, 20, 20, 30, 30}[n])
			}
			a = c.NormalAnim(attackHonorFrames, marks[len(marks)-1])
		} else {
			travel, ok := p["travel"]
			if !ok {
				travel = 10
			}
			marks := attackHitmarks[n]
			for _, m := range marks {
				s.QueueAttack(&normals[n], m, m+travel)
			}
			a = c.NormalAnim(attackFrames, marks[len(marks)-1])
		}
		c.AdvanceNormal()
		return a
	}

	// aim
	aims := [2]flat.Info{{
		ActorIndex:           c.Index,
		Abil:                 "Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Physical,
		Durability:           25,
		Mult:                 aim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   arrow,
	}}
	aims[1] = aims[0]
	aims[1].Abil, aims[1].Element, aims[1].Mult = "Fully-Charged Aimed Shot", attributes.Cryo, fullAim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		if inHonor() {
			s.Fail(errAim)
			return flat.Anim{}
		}
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travel)
		return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
	}

	// dash
	usualDash, dashJump := c.Dash, c.DashJump()
	afterDash := func(a action.Action) int {
		if a == action.ActionJump {
			return dashJump
		}
		return skillDashLength
	}
	c.Dash = func(p flat.Params) flat.Anim {
		if !inHonor() {
			return usualDash(p)
		}
		s.DashCD()
		c.DashStamIn(skillDashLength)
		return flat.Anim{Fn: afterDash, Length: skillDashLength, CanQueue: dashJump, State: action.DashState}
	}

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 15*60, true)
			s.QueueParticle(5, attributes.Cryo, c.ParticleDelay)
		}
	}
	crownArea := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, crownRadius))
	big := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, burstRadius))
	aiTap := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Polestar's Divine Judgment (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillTap[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, skillRadius)),
	}
	aiHold := aiTap
	aiHold.Abil, aiHold.Mult = "Polestar's Divine Judgment (Hold)", skillHold[c.TalentSkill()]
	aiCrown := aiTap
	aiCrown.Abil, aiCrown.Mult = "Palestar Crown", skillCrown[c.TalentSkill()]
	aiCrown.ICDTag, aiCrown.ICDGroup = attacks.ICDTagElementalArt, attacks.ICDGroupAnastasyaSkill
	aiCrown.At = crownArea
	crowns := forms(aiCrown, skillCrownSSC[c.TalentSkill()], skillCrownSSw[c.TalentSkill()])
	burstCrowns := stellar("Palestar Crown (Burst)", burstLoveCrownSSC[c.TalentBurst()], burstLoveCrownSSw[c.TalentBurst()], crownArea)
	burstCrownHit := flat.Fn(func(int) { s.QueueAttack(&burstCrowns[radiance()], 0, 0) })
	secondCrown := flat.Fn(func(int) {
		s.QueueAttack(&crowns[radiance()], 0, 0)
		if seal.active && seal.blessing == love {
			s.After(burstCrownHit, 0, crownThirdHit)
		}
	})
	var crown flat.Fn
	crown = func(src int) {
		if st.skillSrc != src || !c.StatusIsActive(tapK) {
			return
		}
		s.QueueAttack(&crowns[radianceNone], 0, 0)
		s.After(secondCrown, 0, crownSecondHit)
		c.QueueTask(crown, src, crownInterval)
	}
	a1OnSkill := func() {
		if asc >= 1 {
			for _, x := range s.Chars {
				x.AddStatus(a1K, 20*60, true)
			}
		}
	}
	c6OnSkill := func(ready, on flat.Key) {
		if cons < 6 || c.StatusIsActive(c6ICD) {
			return
		}
		c.AddStatus(c6ICD, 15*60, true)
		c.DeleteStatus(c6LoveRdy)
		c.DeleteStatus(c6HonRdy)
		c.DeleteStatus(c6Love)
		c.DeleteStatus(c6Honor)
		c.AddStatus(ready, c6Dur, true)
		c.AddStatus(on, c6Dur, true)
	}
	tapHit := flat.Fn(func(src int) {
		s.QueueAttack(&aiTap, 0, 0, particle)
		c.QueueTask(crown, src, skillFirstTickDelay)
	})
	tap := func() flat.Anim {
		st.skillSrc = s.F
		if inHonor() {
			endHonor()
		}
		c.QueueTask(tapHit, s.F, skillTapHitmark)
		c.AddStatus(tapK, skillTapDur+c.StatusDuration(freezeK), true)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 14)
		a1OnSkill()
		if cons >= 2 {
			c.AddStatus(c2Love, 30*60, true)
		}
		c6OnSkill(c6LoveRdy, c6Love)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}
	holdStart := flat.Fn(func(int) {
		endSeal()
		st.triumphReady = false
		c.DeleteStatus(tapK)
		c.DeleteStatus(burstK)
		c.DeleteStatus(freezeK)
		a1OnSkill()
		c.AddStatus(holdK, skillHoldDur, true)
		c.SetCD(action.ActionSkill, 15*60)
		if cons >= 2 {
			c.AddStatus(c2Honor, 15*60, true)
		}
		c6OnSkill(c6HonRdy, c6Honor)
	})
	holdHit := flat.Fn(func(int) { s.QueueAttack(&aiHold, 0, 0, particle) })

	// triumph and doom
	triumphs := [2][3]flat.Info{
		stellar("Triumph", burstLoveTriumphSSC[c.TalentBurst()], burstLoveTriumphSSw[c.TalentBurst()], big),
		stellar("Triumph (C6)", burstLoveTriumphSSC[c.TalentBurst()]*2, burstLoveTriumphSSw[c.TalentBurst()]*2,
			s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, burstRadius))),
	}
	triumphHit := flat.Fn(func(i int) { s.QueueAttack(&triumphs[i][radiance()], 0, 0) })
	aiDoom := aiTap
	aiDoom.Abil, aiDoom.Mult = "Doom 1", burstHonorSkill1[c.TalentBurst()]
	aiDoom.ICDTag = attacks.ICDTagAnastasyaDoom
	aiDoom.At = big
	var dooms [4][3]flat.Info // the last one is that of c6
	for i := range dooms {
		n, abil := i, fmt.Sprintf("Doom %v", i+1)
		if i == 3 {
			n, abil = 2, "Doom 3 (C6)"
		}
		dooms[i] = stellar(abil, burstHonorSkillSSC[n][c.TalentBurst()], burstHonorSkillSSw[n][c.TalentBurst()], big)
	}
	doomHit := flat.Fn(func(x int) {
		i := x & 3
		mult := 1.0
		if i == 3 {
			mult = 2.5
		}
		if x&4 != 0 {
			mult *= 1 + 0.3
		} else {
			mult *= 1
		}
		ai := dooms[i][radiance()]
		ai.Mult *= mult
		st.c6Override = i == 3
		s.QueueAttack(&ai, 0, 0)
		st.c6Override = false
	})
	doom := func(i int) flat.Anim {
		n := min(i, 2)
		x := i
		if c2Mult() > 0 {
			x |= 4
		}
		marks := skillDoomHitmarks[n]
		c.QueueTask(doomHit, x, marks[len(marks)-1])
		return flat.AbilAnim(skillDoomFrames[n], skillDoomFrames[n][action.ActionDash], action.SkillState)
	}
	errHonor := fmt.Errorf("%v: skill[unseal] needs the Blessing of Honor", c.Base.Key)
	errSealed := fmt.Errorf("%v: the character to unseal is not sealed", c.Base.Key)
	c.Skill = func(p flat.Params) flat.Anim {
		if st.triumphReady {
			st.triumphReady = false
			endSeal()
			s.After(triumphHit, 0, skillTriumphHitmark)
			return flat.AbilAnim(skillTriumphFrames, skillTriumphFrames[action.ActionDash], action.SkillState)
		}
		if n := p["unseal"]; n > 0 {
			if !inHonor() {
				s.Fail(errHonor)
				return flat.Anim{}
			}
			if !canUnseal(n) {
				s.Fail(errSealed)
				return flat.Anim{}
			}
			num := seal.dooms
			seal.dooms++
			if num == 0 {
				ai := aiDoom
				ai.Mult *= 1 + c2Mult()
				for _, m := range skillDoomHitmarks[0][:5] {
					s.QueueAttack(&ai, m, m)
				}
			}
			a := doom(num)
			unseal(s.Chars[n-1])
			left := false
			for _, x := range s.Chars {
				left = left || x.Sealed
			}
			if !left {
				endSeal()
			}
			c.DeleteStatus(c6HonRdy)
			return a
		}
		if c6Ready() {
			c.DeleteStatus(c6HonRdy)
			return doom(3)
		}
		if p["hold"] > 0 {
			st.skillSrc = s.F // stops the crown
			c.QueueTask(holdStart, 0, 15)
			c.QueueTask(holdHit, 0, skillHoldHitmark)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
		}
		return tap()
	}

	// burst
	aiBurst := aiTap
	aiBurst.Abil, aiBurst.AttackTag, aiBurst.Mult = "To the New World", attacks.AttackTagElementalBurst, burstLove[c.TalentBurst()]
	aiBurst.At = big
	loveHit := flat.Fn(func(int) {
		s.QueueAttack(&aiBurst, 0, 0)
		c.AddStatus(burstK, burstLoveDur, true)
		c.ExtendStatus(tapK, burstLoveDur-c.StatusDuration(freezeK))
		c.AddStatus(freezeK, burstLoveDur, true)
		startSeal(love)
	})
	honorSeal := flat.Fn(func(int) { startSeal(honor) })
	dawns := stellar("The Evernight Yields to Dawn", burstHonorSSC[c.TalentBurst()], burstHonorSSw[c.TalentBurst()], big)
	honorHit := flat.Fn(func(int) {
		ai := dawns[radiance()]
		ai.Mult *= 1 + c2Mult()
		s.QueueAttack(&ai, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.ConsumeEnergy(7)
		c.SetCD(action.ActionBurst, 18*60)
		if inHonor() {
			c.ExtendStatus(holdK, burstHonorSeal)
			c.QueueTask(honorSeal, 0, burstHonorSeal)
			c.QueueTask(honorHit, 0, burstHonorHitmark)
			return flat.AbilAnim(burstHonorFrames, burstHonorFrames[action.ActionSwap], action.BurstState)
		}
		c.ExtendStatus(tapK, burstLoveHitmark)
		c.QueueTask(loveHit, 0, burstLoveHitmark)
		return flat.AbilAnim(burstLoveFrames, burstLoveFrames[action.ActionSkill], action.BurstState)
	}

	// a1 with c1 and c4
	isShared := func(x *flat.Char) bool { return st.shared[x.Index] || x.StatusIsActive(a1Sealed) }
	sealedCount := func() (n int) {
		for _, x := range s.Chars {
			if isShared(x) {
				n++
			}
		}
		return n
	}
	a1Mult := 1.0
	if cons >= 4 {
		a1Mult += 0.3
	}
	a1Stats := []attributes.Stat{attributes.CD, attributes.ATKP, attributes.EM}
	c1Base := func(x *flat.Char, i int) float64 {
		switch cryo := x.Base.Element == attributes.Cryo; {
		case i == 0:
			return 0.12 * a1Mult
		case i == 1 && cryo:
			return 0.15 * a1Mult
		case i == 2 && !cryo:
			return 60 * a1Mult
		}
		return 0
	}
	c1Buff := func(x *flat.Char, i int) float64 {
		if !c.StatusIsActive(a1K) {
			return 0
		}
		v := c1Base(x, i)
		if st.c6Override && x == c {
			for _, y := range s.Chars {
				if y != c {
					v += c1Base(y, i)
				}
			}
			return v
		}
		if isShared(x) {
			return v
		}
		unsealed := len(s.Chars) - sealedCount()
		for _, y := range s.Chars {
			if y == x || !isShared(y) {
				continue
			}
			mult := 1.0 / float64(unsealed)
			if y == c {
				mult *= 3.0
			}
			v += c1Base(y, i) * mult
		}
		return v
	}
	a1Buff := func(x *flat.Char) float64 {
		if !c.StatusIsActive(a1K) || isShared(x) {
			return 0
		}
		const base = 0.12
		n := sealedCount()
		return base + base*float64(n)/float64(len(s.Chars)-n)
	}

	return func() {
		stars := burstLoveStellar[c.TalentBurst()]
		for _, x := range s.Chars {
			x.AddReactBonusMod(s.Key(burstLoveKey+"-buff"), -1, false, func(ai *flat.Info) float64 {
				if !ai.AttackTag.IsStellar() || !c.StatusIsActive(burstK) {
					return 0
				}
				return stars
			})
		}
		s.OnSwap(func(prev, next int) {
			if prev == c.Index {
				if inHonor() {
					endHonor()
				} else if seal.active && seal.blessing == love {
					c.Sealed = true
					st.shared[c.Index] = true
					s.After(tick, seal.src, unsealTick)
					window(seal.src)
				}
			}
			if next == c.Index && st.triumphReady {
				s.Exec(action.ActionSkill, nil)
			}
		})
		s.OnEnemyHit(func(h *flat.Hit) {
			if !c.Sealed || !h.AttackTag.IsStellar() || c.StatusIsActive(hitICD) || seal.windowPoints >= loveHitWindowCap {
				return
			}
			c.AddStatus(hitICD, loveHitICD, false)
			seal.windowPoints += loveHitPoints
			addPoints(loveHitPoints)
		})
		if asc >= 1 {
			for _, x := range s.Chars {
				if cons >= 1 {
					s.StatModsFn(a1Key+"-buff", -1, false, a1Stats, func(i int) float64 { return c1Buff(x, i) })(x)
				} else {
					x.AddStatMod(flat.StatMod{Key: s.Key(a1Key + "-buff"), Dur: -1, Stat: attributes.CD, Fn: func() float64 { return a1Buff(x) }})
				}
			}
		}
		if asc >= 4 {
			s.StellarBonus(0.1, 3, 1)
		}
		base := func() float64 { return min(c.TotalAtk()/100.0*0.007, 0.14) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag.IsStellarDirect() {
				h.BaseDmgBonus += base()
			}
		})
		s.OnStellarContribution(func(h *flat.Hit) { h.BaseDmgBonus += base() })
		if cons >= 2 {
			for _, x := range s.Chars {
				x.AddAttackMod(s.Key(c2LoveKey+"-buff"), -1, false, func(h *flat.Hit) {
					if h.AttackTag.IsStellarDirect() && c.StatusIsActive(c2Love) {
						h.Stats[attributes.CD] += 0.5
					}
				})
			}
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag.IsStellarDirect() {
					h.Elevation += 0.05
				}
			})
			s.OnStellarContribution(func(h *flat.Hit) {
				h.Elevation += 0.05
				if c.StatusIsActive(c2Love) {
					h.Stats[attributes.CD] += 0.5
				}
			})
		}
		if cons >= 6 {
			s.OnSwap(func(prev, _ int) {
				if prev == c.Index && c.StatusIsActive(c6LoveRdy) {
					c.DeleteStatus(c6LoveRdy)
					s.After(triumphHit, 1, skillTriumphHitmark)
				}
			})
			raise := func(h *flat.Hit) {
				switch {
				case c.StatusIsActive(c6Love):
					h.Elevation += 0.1
				case c.StatusIsActive(c6Honor) && h.ActorIndex == c.Index:
					h.Elevation += 0.2
				}
			}
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag.IsStellarDirect() {
					raise(h)
				}
			})
			s.OnStellarContribution(raise)
		}
	}
}
