package wriothesley

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Wriothesley, newFlat, "4f7a71c7ca3a1608") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 12, 4
	cons, asc := c.Cons, c.Base.Ascension
	rev := c.Switch("revelation")
	st := flat.Keep(s, &struct {
		saved     int // the normal attack to go on with after a dash or a skill
		a4        int
		n5, longE bool // c1
		luster    flat.Info
		lusterSt  attributes.Stats
		burst     attributes.Stats
	}{})
	var (
		skillK  = s.Key(skillKey)
		loseHP  = s.Key(skillLoseHPICDKey)
		partICD = s.Key(particleICDKey)
		ousia   = s.Key(burstOusiaICDKey)
		a1K     = s.Key(a1Status)
		a1ICDK  = s.Key(a1ICDKey)
		healICD = s.Key(a1StellarHealICDKey)
		c1K     = s.Key(c1Status)
		c1ICDK  = s.Key(c1ICDKey)
		c1CA    = s.Key(c1Status + "-revelation-ca")
		c1N5    = s.Key(c1Status + "-revelation-n5")
		c4K     = s.Key(c4Status)
		field   = s.PolestarField()
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("wriothesley %v[%v]", a, k)
		}
		if a == action.ActionCharge && asc < 1 {
			flat.Refuse("wriothesley's charged attack below ascension 1")
		}
	}
	radiance := func() bool { return rev && c.StatusIsActive(field) }
	enhanced := func() bool { return c.StatusIsActive(skillK) && c.HPRatio() > 0.5 }
	low := func() bool { return c.HPRatio() < 0.6 }
	lusterReady := func() bool { return asc >= 1 && radiance() && low() }
	rebukeReady := func() bool {
		switch {
		case asc < 1:
			return false
		case cons >= 1:
			return st.n5 || low() && !c.StatusIsActive(c1ICDK)
		}
		return low() && !c.StatusIsActive(a1ICDK)
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && (rebukeReady() || lusterReady()) {
			return 0
		}
		return -1
	}
	number := func(f func() bool) func() int {
		return func() int {
			if f() {
				return 1
			}
			return 0
		}
	}
	c.Fields = map[string]func() int{"gracious-rebuke": number(rebukeReady), "gracious-rebuke-unveiling": number(lusterReady)}
	c.Invalid = func(a action.Action) error {
		if _, last := s.LastAction(); a == action.ActionCharge && last != action.ActionAttack {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	forget := func() {
		if _, last := s.LastAction(); last != action.ActionAttack && last != action.ActionSkill {
			st.saved = 0
		}
	}
	// c2 while the edict has all its stacks
	edict := func() bool { return rev && cons >= 2 && asc >= 4 && st.a4 >= 5 }
	addC6 := func(x *attributes.Stats) {
		if cons >= 6 {
			x[attributes.CR] += 0.1
			x[attributes.CD] += 0.8
		}
	}
	rebukeHeal := 0.3
	if cons >= 4 {
		rebukeHeal = 0.5
	}
	heal := func(part float64) { s.Heal(c.Index, c.Index, part*c.MaxHP(), c.Stat(attributes.Heal)) }
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, true)
			s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
		}
	}
	penalty := func(*flat.Hit) {
		if !c.StatusIsActive(loseHP) {
			c.AddStatus(loseHP, skillLoseHPICD, true)
			s.Drain(c.Index, 0.045*c.MaxHP())
		}
	}
	longerSkill := func() {
		if !st.longE && c.StatusIsActive(skillK) {
			c.ExtendStatus(skillK, c1SkillExtension)
			st.longE = true
		}
	}
	// a bonus for the next hit with the tag
	once := func(k flat.Key, tag attacks.AttackTag) func() {
		over := flat.Fn(func(int) { c.DeleteReactBonusMod(k) })
		f := func(ai *flat.Info) float64 {
			if ai.ExtraTag != tag {
				return 0
			}
			s.After(over, 0, 0)
			return 0.5
		}
		return func() { c.AddReactBonusMod(k, 5*60, true, f) }
	}
	nextCA, nextN5 := once(c1CA, attacks.AttackTagWrioSSCCA), once(c1N5, attacks.AttackTagWrioSSCN5)

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var areas [2][normalHitNum]*flat.Pattern
	for i := range areas {
		for n, x := range attackHitboxes[i] {
			areas[i][n] = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[i]}, x[0], x[1]))
		}
	}
	var normals, better, conduct [normalHitNum][2]flat.Info
	for n := range normals {
		for i := range attack[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n+1),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeDefault,
				Element:            attributes.Cryo,
				Durability:         25,
				Mult:               attack[n][i][c.TalentAttack()],
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: true,
			}
			normals[n][i] = ai
			ai.Abil += " (Enhanced)"
			ai.Mult *= skill[c.TalentSkill()]
			better[n][i] = ai
			ai.Abil += stellarConductText
			ai.AttackTag = attacks.AttackTagDirectStellarConduct
			ai.IgnoreDefPercent = 1
			ai.Durability = 0
			if n == 4 {
				ai.ExtraTag = attacks.AttackTagWrioSSCN5
				ai.Mult *= 0.8
			} else {
				ai.Mult *= 0.6
			}
			conduct[n][i] = ai
		}
	}
	onN5 := func(*flat.Hit) {
		if radiance() && enhanced() {
			nextCA()
		} else if c.StatusIsActive(skillK) && !c.StatusIsActive(c1ICDK) {
			st.n5 = true
		}
	}
	normalHit := flat.Fn(func(x int) {
		n, i := x>>1, x&1
		e := enhanced()
		ai := normals[n][i]
		if e {
			switch r := radiance(); {
			case r && (n == 2 || n == 4):
				ai = conduct[n][i]
				if edict() {
					ai.Mult *= 1 + 0.5
				}
			case !r && edict():
				ai = better[n][i]
				ai.Mult *= 1 + 0.25
			default:
				ai = better[n][i]
			}
			ai.At = areas[1][c.NormalCounter]
		} else {
			ai.At = areas[0][c.NormalCounter]
		}
		var stats attributes.Stats
		c.Snapshot(&ai, &stats)
		if e && radiance() {
			addC6(&stats)
		}
		lvl := c.Base.Level
		switch c1 := cons >= 1 && n == 4; {
		case c1 && e:
			s.QueueAttackWithSnap(&ai, &stats, lvl, 0, onN5, particle, penalty)
		case c1:
			s.QueueAttackWithSnap(&ai, &stats, lvl, 0, onN5)
		case e:
			s.QueueAttackWithSnap(&ai, &stats, lvl, 0, particle, penalty)
		default:
			s.QueueAttackWithSnap(&ai, &stats, lvl, 0)
		}
		if n == 4 && cons >= 6 && ai.AttackTag == attacks.AttackTagDirectStellarConduct && enhanced() {
			ai.Abil = "Normal 5 (Enhanced) (C6)" + stellarConductText
			ai.Mult *= 0.2
			ai.IsDeployable = true
			s.QueueAttackWithSnap(&ai, &stats, lvl, 0, particle)
		}
	})
	c.Attack = func(flat.Params) flat.Anim {
		if x := s.State(); x == action.DashState || x == action.SkillState {
			c.NormalCounter = st.saved
		}
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range attack[n] {
			c.QueueTask(normalHit, n<<1|i, marks[i])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		st.saved = c.NormalCounter
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Charge Attack",
		AttackTag:        attacks.AttackTagExtra,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         110,
		Element:          attributes.Cryo,
		Durability:       25,
		Mult:             charge[c.TalentAttack()],
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.09 * 60,
		At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1.2}, 2.8, 3.6)),
	}
	rebukeArea := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.8}, 4, 5))
	rebukeK, rebukeICD, rebukeDmg, rebukeWait := a1K, a1ICDK, 0.5, a1ICD
	if cons >= 1 {
		rebukeK, rebukeICD, rebukeDmg, rebukeWait = c1K, c1ICDK, 2.0, c1ICD
	}
	rebuked := func(*flat.Hit) {
		if !c.StatusIsActive(rebukeK) {
			return
		}
		c.DeleteStatus(rebukeK)
		c.AddStatus(rebukeICD, rebukeWait, true)
		if cons >= 1 {
			longerSkill()
		}
		heal(rebukeHeal)
	}
	aiLuster := aiCharge
	aiLuster.Abil, aiLuster.AttackTag, aiLuster.ExtraTag = "Luster: Vaulting Fist"+stellarConductText, attacks.AttackTagDirectStellarConduct, attacks.AttackTagWrioSSCCA
	aiLuster.Durability, aiLuster.IgnoreDefPercent = 0, 1
	aiLuster.HitlagHaltFrames = 0.12 * 60
	aiLuster.At = rebukeArea
	lusterHeal := func(*flat.Hit) {
		if !c.StatusIsActive(healICD) {
			c.AddStatus(healICD, 2*60, true)
			heal(0.3)
		}
	}
	lusterC1 := func(*flat.Hit) {
		if cons >= 1 && radiance() {
			nextN5()
			longerSkill()
		}
	}
	lusterHit := flat.Fn(func(int) {
		s.QueueAttackWithSnap(&st.luster, &st.lusterSt, c.Base.Level, 0, lusterHeal, lusterC1)
		if cons >= 6 {
			ai := st.luster
			ai.Abil = "Luster: Vaulting Fist (C6)" + stellarConductText
			ai.Mult *= 0.2
			ai.IsDeployable = true
			s.QueueAttackWithSnap(&ai, &st.lusterSt, c.Base.Level, 0)
		}
	})
	chargeAnim := flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	c.Charge = func(flat.Params) flat.Anim {
		if lusterReady() {
			st.luster = aiLuster
			if edict() && c.StatusIsActive(skillK) {
				st.luster.Mult *= 1 + 0.5
			}
			c.Snapshot(&st.luster, &st.lusterSt)
			addC6(&st.lusterSt)
			c.QueueTask(lusterHit, 0, chargeHitmark)
			return chargeAnim
		}
		ai := aiCharge
		var stats attributes.Stats
		c.Snapshot(&ai, &stats)
		ready := rebukeReady()
		if ready {
			st.n5 = false
			c.AddStatus(rebukeK, -1, false)
			ai.Abil = "Rebuke: Vaulting Fist"
			ai.HitlagFactor = 0.03
			ai.HitlagHaltFrames = 0.12 * 60
			ai.At = rebukeArea
			stats[attributes.DmgP] += rebukeDmg
			addC6(&stats)
		}
		if edict() && c.StatusIsActive(skillK) && !radiance() {
			ai.Mult *= 1 + 0.3
		}
		if !ready {
			s.QueueAttackWithSnap(&ai, &stats, c.Base.Level, chargeHitmark)
			return chargeAnim
		}
		s.QueueAttackWithSnap(&ai, &stats, c.Base.Level, chargeHitmark, rebuked, particle)
		if cons >= 6 {
			ai.Abil += " (C6)"
			ai.StrikeType = attacks.StrikeTypeDefault
			ai.PoiseDMG = 50
			s.QueueAttackWithSnap(&ai, &stats, c.Base.Level, chargeHitmark, rebuked, particle)
		}
		return chargeAnim
	}

	// dash
	usual := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		forget()
		return usual(p)
	}

	// skill
	a4 := flat.StatMod{Key: s.Key("wriothesley-a4"), Dur: 10*60 + skillCDDelay, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 { return float64(st.a4) * 0.06 }}
	c.Skill = func(flat.Params) flat.Anim {
		forget()
		if asc >= 4 {
			st.a4 = 0
		}
		if cons >= 1 {
			st.longE = false
		}
		c.AddStatus(skillK, 10*60+skillCDDelay, true)
		if asc >= 4 {
			c.AddStatMod(a4)
		}
		c.SetCDWithDelay(action.ActionSkill, 16*60, skillCDDelay)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Darkgold Wolfbite",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 8, 16)),
	}
	aiOusia := aiBurst
	aiOusia.Abil, aiOusia.Mult = "Surging Blade", burstOusia[c.TalentBurst()]
	aiOusia.ICDTag, aiOusia.Durability = attacks.ICDTagNone, 0
	aiOusia.HitlagFactor, aiOusia.HitlagHaltFrames = 0.01, 0.03*60
	aiOusia.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 10, 16))
	blade := flat.Fn(func(int) {
		if !c.StatusIsActive(ousia) {
			c.AddStatus(ousia, 10*60, true)
			s.QueueAttackWithSnap(&aiOusia, &st.burst, c.Base.Level, 0)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		c.Snapshot(&ai, &st.burst)
		if asc >= 4 && cons >= 2 && c.StatusIsActive(skillK) {
			st.burst[attributes.DmgP] += 0.4 * float64(st.a4)
		}
		for _, m := range burstHitmarks {
			s.QueueAttackWithSnap(&ai, &st.burst, c.Base.Level, m)
		}
		c.QueueTask(blade, 0, burstOusiaHitmark)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(5)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatusIsActive(skillK) {
				c.DeleteStatus(skillK)
			}
		})
		if rev {
			c.AddReactBonusMod(s.Key(a1StellarKey), -1, false, func(ai *flat.Info) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				return 0.3
			})
		}
		if asc >= 4 {
			gain := func() {
				if s.Active() == c.Index && st.a4 < 5 && c.StatusIsActive(skillK) {
					st.a4++
				}
			}
			s.OnHPDrain(func(d flat.Drained) {
				if d.Char == c.Index && d.Amount > 0 {
					gain()
				}
			})
			s.OnHeal(func(h flat.Healed) {
				if h.Target == c.Index && h.Amount > 0 && math.Abs(h.Amount-h.Over) > 1e-9 {
					gain()
				}
			})
		}
		if cons < 4 {
			return
		}
		s.OnHeal(func(h flat.Healed) {
			if h.Target != c.Index || h.Amount <= 0 || h.Over <= 0 || radiance() {
				return
			}
			for _, x := range s.Chars {
				x.DeleteStatMod(c4K)
			}
			if s.Active() == c.Index {
				c.AddStatMod(flat.StatMod{Key: c4K, Dur: 4 * 60, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.2})
				return
			}
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c4K, Dur: 6 * 60, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.1})
			}
		})
		if !rev {
			return
		}
		for _, x := range s.Chars {
			amt := 0.1
			if x == c {
				amt = 0.2
			}
			x.AddStatMod(flat.StatMod{Key: s.Key(c4Status + "-revelation"), Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
				if x.StatModIsActive(c4K) || !radiance() {
					return 0
				}
				return amt
			}})
		}
	}
}
