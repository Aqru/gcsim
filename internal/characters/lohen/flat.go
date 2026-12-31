package lohen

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

func init() { flat.RegisterChar(keys.Lohen, newFlat, "aad55f8a2f86843e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 16
	cons, asc := c.Cons, c.Base.Ascension
	type raid struct{ pierce, will, cd float64 }
	st := flat.Keep(s, &struct {
		joy     int
		will    float64
		willSrc [info.MaxChars][willKinds]int
		raids   int  // special skills in this mode
		extra   bool // the next one makes the mode longer, c6
		cast    int
		going   [4]raid // the last special skills
	}{})
	var (
		skillK   = s.Key(skillKey)
		partICD  = s.Key(particleICDKey)
		spirits  = s.Key(highSpiritsKey)
		spiritCD = s.Key(highSpiritsCDKey)
		c2K      = s.Key(c2Key)
		c2ICD    = s.Key(c2ICDKey)
		c4K      = s.Key(c4Key)
		c6ICD    = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("lohen %v[%v]", a, k)
		}
	}
	maxRaids, maxWill := 3, 100.0
	if cons >= 1 {
		maxWill = 300
	}
	if cons >= 6 {
		maxRaids = 5
	}
	inMode := func() bool { return c.StatusIsActive(skillK) }
	high := func() int { // the level of the skill is one more
		if c.StatusIsActive(spirits) {
			return 1
		}
		return 0
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && inMode() && st.joy >= joyMax }
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && inMode() }
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && inMode() {
			return 10
		}
		return -1
	}
	c.Fields = map[string]func() int{
		"joy": func() int {
			if !inMode() {
				return 0
			}
			return st.joy
		},
		"special-skills": func() int {
			if !inMode() {
				return 0
			}
			return maxRaids - st.raids
		},
	}
	c.Numbers = map[string]func() float64{"will-to-win": func() float64 {
		if !inMode() {
			return 0
		}
		return st.will
	}}

	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 2*60, true)
		s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
	}
	joy := func(name string) flat.CB {
		icd := s.Key(name)
		return func(*flat.Hit) {
			if !inMode() || st.raids >= maxRaids || c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 0.1*60, true)
			st.joy = min(st.joy+17, joyMax)
		}
	}

	// c2
	aiC2 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Evilsbane Blade (C2)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       5,
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 5.5, 5.5)),
	}
	c2EM := flat.StatMod{Key: s.Key("lohen-c2-em"), Dur: 8 * 60, Hitlag: true, Stat: attributes.EM, Val: 200}
	c2CB := func(*flat.Hit) {
		if !c.StatusIsActive(c2K) || !inMode() {
			return
		}
		c.DeleteStatus(c2K)
		s.QueueAttack(&aiC2, 0, 0)
		for _, x := range s.Chars {
			if x != c {
				x.AddStatMod(c2EM)
			}
		}
	}
	c2Gain := func() {
		if cons < 2 || c.StatusIsActive(c2ICD) {
			return
		}
		c.AddStatus(c2ICD, 4*60, true)
		c.AddStatus(c2K, 4*60, true)
	}

	// c6
	c6Ready := func() bool { return cons >= 6 && inMode() && !c.StatusIsActive(c6ICD) }
	c6Refill := func() {
		if !c6Ready() || st.raids >= maxRaids {
			return
		}
		c.AddStatus(c6ICD, 7*60, true)
		st.joy = joyMax
		st.extra = true
	}
	c6CD := func() float64 {
		if cons < 6 || !inMode() {
			return 0
		}
		return 1.75
	}

	// what a special skill or a burst does with the will to win
	useWill := func() float64 {
		if !inMode() {
			return 0
		}
		will := st.will
		if !c6Ready() {
			st.will = 0
		}
		return will
	}
	hex := c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2
	hexK := s.Key(hexereiKey)
	hexMod := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += 0.4
		}
	}
	hexerei := func(will float64) {
		if hex && will >= maxWill/2 {
			c.AddAttackMod(hexK, 6*60, true, hexMod)
		}
	}

	// attack
	inModeOf := func(ai flat.Info, mult float64) flat.Info {
		ai.Abil += " (Masterstroke)"
		ai.Element, ai.IgnoreInfusion = attributes.Cryo, true
		ai.Mult = mult
		return ai
	}
	var normals [3][normalHitNum][]flat.Info // outside of the mode, in it, and with one more level
	for n := range attackHitmarks {
		for i := range attackHitmarks[n] {
			row := min(i, len(attack[n])-1)
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSpear,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][row][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, attackHitboxes[n][i][0], attackHitboxes[n][i][1])),
			}
			normals[0][n] = append(normals[0][n], ai)
			for k := range 2 {
				normals[1+k][n] = append(normals[1+k][n], inModeOf(ai, skillAttack[n][row][c.TalentSkill()+k]))
			}
		}
	}
	form := func() int {
		if inMode() {
			return 1 + high()
		}
		return 0
	}
	joyful := joy(joyAttackKey)
	strike := flat.Fn(func(arg int) {
		ai := &normals[arg>>5][arg>>2&7][arg&3]
		if arg>>5 == 0 {
			s.QueueAttack(ai, 0, 0)
		} else {
			s.QueueAttack(ai, 0, 0, particle, joyful, c2CB)
		}
	})
	c.Attack = func(flat.Params) flat.Anim {
		n, f := c.NormalCounter, form()
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(strike, f<<5|n<<2|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [3]flat.Info
	charges[0] = flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: 1.5}, 3.3, 3)),
	}
	for k := range 2 {
		charges[1+k] = inModeOf(charges[0], skillCharge[c.TalentSkill()+k])
	}
	joyCharge := [2]flat.CB{joy(joyChargeKeys[0]), joy(joyChargeKeys[1])}
	c.Charge = func(flat.Params) flat.Anim {
		f := form()
		for i, m := range chargeHitmarks {
			if f == 0 {
				s.QueueAttack(&charges[f], m, m)
			} else {
				s.QueueAttack(&charges[f], m, m, particle, joyCharge[i], c2CB)
			}
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[1], action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Unforeseen Strike (0 DMG)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	var raidHits [4]flat.Info
	for i := range raidHits {
		raidHits[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Etched Into Bone and Soul",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			StrikeType: attacks.StrikeTypeSpear,
			Element:    attributes.Cryo,
			Durability: 25,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, raidRadius[i])),
		}
	}
	raidTaken := flat.Fn(func(cast int) {
		r := &st.going[cast]
		r.will = useWill()
		r.cd = c6CD()
		r.pierce *= willMult(r.will)
		if st.extra && inMode() {
			st.extra = false
			c.ExtendStatus(skillK, 1.25*60)
		}
	})
	raidHit := flat.Fn(func(arg int) {
		r, i := &st.going[arg>>2], arg&3
		ai := raidHits[i]
		ai.Mult = r.pierce
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		snap[attributes.CD] += r.cd
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 0, particle)
		if i < len(raidHitmarks)-1 {
			return
		}
		hexerei(r.will)
		c6Refill()
		c2Gain()
	})
	spiritDur := 9 * 60
	for _, x := range s.Chars {
		if x != c && max(x.TalentAttack(), x.TalentSkill(), x.TalentBurst()) >= c.TalentSkill() {
			spiritDur = 15 * 60
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		if inMode() {
			st.cast = (st.cast + 1) % len(st.going)
			st.going[st.cast] = raid{pierce: skillPierce[c.TalentSkill()+high()]}
			st.joy = 0
			st.raids++
			c.QueueTask(raidTaken, st.cast, raidStart)
			for i, m := range raidHitmarks {
				c.QueueTask(raidHit, st.cast<<2|i, m)
			}
			return flat.AbilAnim(raidFrames, raidFrames[action.ActionAttack], action.SkillState)
		}
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark)
		st.joy, st.will, st.raids, st.extra = 0, 0, 0, false
		c.AddStatus(skillK, skillDur+skillHitmark, true)
		c.SetCDWithDelay(action.ActionSkill, 18*60, skillHitmark)
		if !c.StatusIsActive(spiritCD) {
			c.AddStatus(spiritCD, 18*60, true)
			c.AddStatus(spirits, spiritDur, true)
		}
		if cons >= 4 {
			if c.Energy < c.EnergyMax {
				c.AddEnergy(15)
			} else {
				c.AddStatus(c4K, 15*60, true)
			}
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
	}

	// burst
	var bursts [2]flat.Info // the last hit reaches further
	for i := range bursts {
		bursts[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Manifest Judgment",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, [...]float64{5, 6.5}[i])),
		}
	}
	gadget := flat.Fn(func(int) {
		if cons >= 4 {
			if inMode() {
				st.will = maxWill
			}
			if c.StatusIsActive(c4K) {
				c.DeleteStatus(c4K)
				c.AddEnergy(15)
			}
		}
		will := useWill()
		hexerei(will)
		ai := bursts[0]
		ai.Mult = burst[c.TalentBurst()] * willMult(will)
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		snap[attributes.CD] += c6CD()
		for i, d := range burstHitmarks {
			if i == len(burstHitmarks)-1 {
				ai.At = bursts[1].At
			}
			s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, d)
		}
	})
	ended := flat.Fn(func(int) {
		c6Refill()
		c2Gain()
	})
	c.Burst = func(flat.Params) flat.Anim {
		if inMode() {
			c.ExtendStatus(skillK, 1.65*60)
		}
		c.QueueTask(gadget, 0, burstGadgetFrame)
		c.QueueTask(ended, 0, burstStateEnd)
		c.ConsumeEnergy(7)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	gainWill := func(from, kind int, amt float64) {
		if s.F < st.willSrc[from][kind] {
			return
		}
		st.willSrc[from][kind] = s.F + willICD
		if cons >= 1 {
			amt *= 5
		}
		st.will = min(st.will+amt, maxWill)
	}
	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				c.DeleteStatus(skillK)
			}
		})
		s.OnEnemyDamage(func(h *flat.Hit) {
			if !inMode() || h.ActorIndex == c.Index || h.Dmg <= 0 {
				return
			}
			base := c.Stat(attributes.BaseATK)
			if h.Dmg >= 10*base {
				gainWill(h.ActorIndex, willBig, 20)
			} else {
				gainWill(h.ActorIndex, willSmall, 1)
			}
			if asc >= 1 && h.Dmg >= 30*base {
				gainWill(h.ActorIndex, willA1, 60)
			}
		})
		if asc >= 4 {
			buff := flat.StatMod{Key: s.Key(a4Key), Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15}
			s.OnReact(func(h *flat.Hit) {
				if !inMode() || h.ActorIndex == c.Index {
					return
				}
				s.Chars[h.ActorIndex].AddStatMod(buff)
				c.AddStatMod(buff)
			}, flat.SwirlCryo, flat.CrystallizeCryo, flat.Superconduct, flat.Freeze, flat.Melt, flat.StellarSwirl, flat.StellarConduct)
		}
	}
}
