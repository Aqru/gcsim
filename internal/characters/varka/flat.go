package varka

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Varka, newFlat, "9598d5f44159f797") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 21, 4
	c.SetNumCharges(flat.SpecialSkill, 2)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		reduced int // times that normal attacks have shortened the cooldown since the skill
		a1      float64
		a4      int
		c1      bool // the next special skill is stronger
		speed   float64
	}{})
	var (
		skillK    = s.Key(skillKey)
		partICD   = s.Key(particleICDKey)
		a4K       = s.Key(a4Key)
		a4ICD     = s.Key(a4ICDKey)
		freeSkill = s.Key(c6FreeSkillKey)
		freeCA    = s.Key(c6FreeCAKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("varka %v[%v]", a, k)
		}
	}

	// the element of a teammate that he takes
	count := map[attributes.Element]int{}
	for _, x := range s.Chars {
		count[x.Base.Element]++
	}
	conv := defaultConversionElement
	twoPHEC := false
	for _, ele := range []attributes.Element{attributes.Cryo, attributes.Electro, attributes.Hydro, attributes.Pyro} { // the last one counts
		if count[ele] > 0 {
			conv = ele
		}
		twoPHEC = twoPHEC || count[ele] >= 2
	}
	converts := conv != defaultConversionElement
	a1Mult := 1.0
	if asc >= 1 {
		switch twoAnemo := count[attributes.Anemo] >= 2; {
		case twoAnemo && twoPHEC:
			a1Mult = a1Multiplier[2]
		case twoAnemo || twoPHEC:
			a1Mult = a1Multiplier[1]
		default:
			a1Mult = a1Multiplier[0]
		}
	}

	// in his mode the skill has another cooldown, and a charged attack may use it too
	special := func() bool { return converts && c.StatusIsActive(skillK) }
	c.Alias = func(a action.Action) action.Action {
		if a == action.ActionSkill && special() {
			return flat.SpecialSkill
		}
		return a
	}
	c.AliasToo = true
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && c.StatusIsActive(freeSkill) && special()
	}
	devours := func() bool {
		return special() && (c.Charges(flat.SpecialSkill) > 0 || c.StatusIsActive(freeCA))
	}
	c.Stam = func(a action.Action) float64 {
		switch {
		case a != action.ActionCharge:
			return -1
		case devours():
			return 0
		}
		return 50
	}

	// attack
	windupOf := func(walk bool, n int) int {
		switch s.State() {
		case action.Idle, action.SwapState, action.JumpState, action.DashState:
			return n
		case action.WalkState:
			if walk {
				return n
			}
		}
		return 0
	}
	var normals, modeNormals [normalHitNum][]flat.Info
	var late [normalHitNum]func(action.Action) int // with the windup
	for n := range normals {
		late[n] = func(next action.Action) int { return frames.AtkSpdAdjust(attackFrames[n][next], st.speed) + 5 }
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if len(box) == 2 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[n][i],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackCanBeDefenseHalted[n][i],
				At:                 s.Pattern(ap),
			}
			normals[n] = append(normals[n], ai)

			ai.Abil = fmt.Sprintf("Sturm und Drang Normal %v", n)
			ai.Mult = skillAttack[n][i][c.TalentSkill()] * a1Mult
			first := i%2 == 0
			if n == 1 || n == 2 {
				first = !first
			}
			switch {
			case !first:
				ai.Element, ai.ICDTag, ai.IgnoreInfusion = attributes.Anemo, attacks.ICDTagVarkaNormalAttackWind, true
			case converts:
				ai.Element, ai.ICDTag, ai.IgnoreInfusion = conv, attacks.ICDTagVarkaNormalAttackElem, true
			}
			modeNormals[n] = append(modeNormals[n], ai)
		}
	}
	reduction := 30
	if c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2 {
		reduction = 60
	}
	reduce := func(*flat.Hit) {
		if st.reduced >= 15 || !c.StatusIsActive(skillK) {
			return
		}
		st.reduced++
		c.ReduceCD(flat.SpecialSkill, reduction)
	}
	strike := flat.Fn(func(arg int) { s.QueueAttack(&normals[arg>>1][arg&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		mode := c.StatusIsActive(skillK)
		windup := windupOf(mode, 5)
		marks := attackHitmarks[n]
		for i, m := range marks {
			if mode {
				s.QueueAttack(&modeNormals[n][i], m+windup, m+windup, reduce)
			} else {
				c.QueueTask(strike, n<<1|i, m+windup)
			}
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1]+windup)
		if windup > 0 {
			st.speed = a.AtkSpd
			a.Frames, a.Fn = nil, late[n]
			a.Length += windup
		}
		c.AdvanceNormal()
		return a
	}

	// what follows a special skill
	aiC2 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Varka C2",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   20,
		Element:    attributes.Anemo,
		Mult:       8,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7)),
	}
	c2 := func() {
		if cons >= 2 {
			s.QueueAttack(&aiC2, 10, 10)
		}
	}
	strong := func() int {
		if st.c1 {
			st.c1 = false
			return 1
		}
		return 0
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charge",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagNormalAttack,
		StrikeType:   attacks.StrikeTypeBlunt,
		Element:      attributes.Physical,
		Durability:   25,
		HitlagFactor: 0.01,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 2.5)),
	}
	var charges, modeCharges [2]flat.Info
	for i := range charges {
		ai := aiCharge
		ai.PoiseDMG = chargePoiseDmg[i]
		ai.HitlagHaltFrames = chargeHitlagHaltFrames[i] * 60
		ai.CanBeDefenseHalted = chargeCanBeDefenseHalted[i]
		ai.Mult = charge[i][c.TalentAttack()]
		charges[i] = ai

		ai.Abil = "Sturm und Drang Charge"
		ai.Mult = skillCharge[i][c.TalentSkill()] * a1Mult
		switch {
		case i == 1:
			ai.Element, ai.ICDTag, ai.IgnoreInfusion = attributes.Anemo, attacks.ICDTagVarkaExtraAttackWind, true
		case converts:
			ai.Element, ai.ICDTag, ai.IgnoreInfusion = conv, attacks.ICDTagVarkaExtraAttackElem, true
		default:
			ai.ICDTag = attacks.ICDTagExtraAttack
		}
		modeCharges[i] = ai
	}
	var devour [2][4]flat.Info // usual and with c1
	around3 := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3))
	for k := range devour {
		for i := range devour[k] {
			ai := aiCharge
			ai.Abil = "Azure Devour"
			ai.IgnoreInfusion = true
			ai.Element, ai.ICDTag = conv, attacks.ICDTagVarkaExtraAttackElem
			if i%2 == 1 {
				ai.Element, ai.ICDTag = attributes.Anemo, attacks.ICDTagVarkaExtraAttackWind
			}
			ai.PoiseDMG = azureDevourPoiseDmg[i]
			ai.HitlagHaltFrames = azureDevourHitlagHaltFrames[i] * 60
			ai.CanBeDefenseHalted = azureDevourCanBeDefenseHalted[i]
			ai.Mult = skillAzureDevour[i][c.TalentSkill()] * a1Mult * float64(k+1)
			ai.At = around3
			devour[k][i] = ai
		}
	}
	const chargeWindup = 14
	shifted := func(fr []int) (r [2][]int) {
		r[0] = fr
		for _, x := range fr {
			r[1] = append(r[1], x+chargeWindup)
		}
		return r
	}
	chargeFr, devourFr := shifted(chargeFrames), shifted(azureDevourFrames)
	c.Charge = func(flat.Params) flat.Anim {
		w := 1 // the hits do not wait for the windup
		if x := s.State(); x == action.NormalAttackState || x == action.ChargeAttackState {
			w = 0
		}
		if !devours() {
			hits := &charges
			if c.StatusIsActive(skillK) {
				hits = &modeCharges
			}
			for i, m := range chargeHitmarks {
				s.QueueAttack(&hits[i], m, m)
			}
			return flat.AbilAnim(chargeFr[w], chargeHitmarks[1]+w*chargeWindup, action.ChargeAttackState)
		}
		free := c.StatusIsActive(freeCA)
		hits := &devour[strong()]
		for i, m := range azureDevourHitmarks {
			s.QueueAttack(&hits[i], m, m)
		}
		if free {
			c.DeleteStatus(freeCA)
		} else {
			c.SetCD(flat.SpecialSkill, fourWindsCD)
			if cons >= 6 {
				c.AddStatus(freeSkill, c6Dur, true)
			}
		}
		c2()
		return flat.AbilAnim(devourFr[w], azureDevourHitmarks[3]+w*chargeWindup, action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Windbound Execution",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           100,
		Element:            attributes.Anemo,
		Durability:         25,
		Mult:               skillInitial[c.TalentSkill()],
		HitlagHaltFrames:   0.09 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	var winds [2][2]flat.Info // usual and with c1
	around6 := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5))
	for k := range winds {
		for i := range winds[k] {
			ai := aiSkill
			ai.Abil = "Four Winds' Ascension"
			ai.PoiseDMG = fourWindsPoiseDmg[i]
			if i == 0 {
				ai.Element = conv
			}
			ai.Mult = skillAscension[i][c.TalentSkill()] * a1Mult * float64(k+1)
			ai.ExtraTag = attacks.AttackTagVarkaSpecial
			ai.HitlagHaltFrames = fourWindsHitHaltFrame[i] * 60
			ai.CanBeDefenseHalted = fourWindsCanBeDefHalted[i]
			ai.At = around6
			winds[k][i] = ai
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		s.QueueParticle(6, attributes.Anemo, c.ParticleDelay)
	}
	enter := flat.Fn(func(int) {
		c.AddStatus(skillK, 12*60, true)
		if !converts {
			return
		}
		st.reduced = 0
		c.DiscardCD(flat.SpecialSkill, fourWindsCD)
		for range c.Charges(flat.SpecialSkill) {
			c.SetCD(flat.SpecialSkill, fourWindsCD)
		}
		if cons >= 1 {
			st.c1 = true
			c.ResetCD(flat.SpecialSkill)
		}
	})
	windsCD := flat.Fn(func(int) {
		c.SetCD(flat.SpecialSkill, fourWindsCD)
		if cons >= 6 {
			c.AddStatus(freeCA, c6Dur, true)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		if !special() {
			s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
			c.QueueTask(enter, 0, skillHitmark-1)
			c.SetCDWithDelay(action.ActionSkill, skillCD, 39)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
		}
		free := c.StatusIsActive(freeSkill)
		hits := &winds[strong()]
		for i, m := range fourWindsHitmark {
			s.QueueAttack(&hits[i], m, m)
		}
		if free {
			c.DeleteStatus(freeSkill)
		} else {
			c.QueueTask(windsCD, 0, 39)
		}
		c2()
		return flat.AbilAnim(specialSkillFrames, specialSkillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	var bursts [2]flat.Info
	for i := range bursts {
		bursts[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Northwind Avatar",
			AttackTag:  attacks.AttackTagElementalBurst,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   burstPoiseDmg[i],
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       burst[i][c.TalentBurst()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 7)),
		}
	}
	if converts {
		bursts[0].Element = conv
	}
	c.Burst = func(flat.Params) flat.Anim {
		for i, m := range burstHitmark {
			s.QueueAttack(&bursts[i], m, m)
		}
		c.ExtendStatus(skillK, 2.3*60)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatusIsActive(skillK) {
				c.DeleteStatus(skillK)
			}
		})
		if asc >= 1 {
			buff := func() float64 { return st.a1 }
			c.AddStatMod(flat.StatMod{Key: s.Key("varka-a1-anemo"), Dur: -1, Stat: attributes.AnemoP, Fn: buff})
			c.AddStatMod(flat.StatMod{Key: s.Key("varka-a1-" + conv.String()), Dur: -1, Stat: attributes.EleToDmgP(conv), Fn: buff})
			var update flat.Fn
			update = func(int) {
				st.a1 = min(c.NonExtraAtk()*0.1/1000, 0.25)
				c.QueueTask(update, 0, 60)
			}
			update(0)
		}
		swirls := []flat.React{flat.SwirlPyro, flat.SwirlHydro, flat.SwirlElectro, flat.SwirlCryo, flat.StellarSwirl}
		if asc >= 4 {
			s.OnReact(func(h *flat.Hit) {
				x := s.Chars[h.ActorIndex]
				if x.StatusIsActive(a4ICD) {
					return
				}
				x.AddStatus(a4ICD, 1*60, true)
				if c.StatusIsActive(a4K) {
					st.a4 = min(st.a4+1, 4)
				} else {
					st.a4 = 1
				}
				c.AddStatus(a4K, 8*60, true)
			}, swirls...)
			c.AddAttackMod(s.Key("varka-a4"), -1, false, func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra && h.ExtraTag != attacks.AttackTagVarkaSpecial {
					return
				}
				if c.StatusIsActive(a4K) {
					h.Stats[attributes.DmgP] += float64(st.a4) * 0.075
				}
			})
		}
		if cons >= 4 {
			anemo := flat.StatMod{Key: s.Key(c4Key + "-" + attributes.Anemo.String()), Dur: 10 * 60, Hitlag: true, Stat: attributes.AnemoP, Val: 0.2}
			for i, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo, attributes.Cryo} {
				other := anemo
				other.Key, other.Stat = s.Key(c4Key+"-"+ele.String()), attributes.EleToDmgP(ele)
				s.OnReact(func(h *flat.Hit) {
					if h.ActorIndex != c.Index {
						return
					}
					for _, x := range s.Chars {
						x.AddStatMod(anemo)
					}
					for _, x := range s.Chars {
						x.AddStatMod(other)
					}
				}, swirls[i])
			}
		}
		if cons >= 6 {
			c.AddStatMod(flat.StatMod{Key: s.Key("varka-c6-cdmg"), Dur: -1, Stat: attributes.CD, Fn: func() float64 { return float64(st.a4) * 0.2 }})
		}
	}
}
