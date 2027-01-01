package yunjin

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.YunJin, newFlat, "9bd87674acdd33a1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		left [info.MaxChars]int // attacks with the bonus of the burst
	}{})
	var (
		q       = s.Key(burstBuffKey)
		partICD = s.Key(particleICDKey)
		c2K     = s.Key(c2Key)
		c6K     = s.Key(c6Key)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "hold" && k != "perfect" || v < 0 {
				flat.Refuse("yunjin %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		at := s.Pattern(ap)
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at,
			})
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(hit, n<<1|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	var aiSkill [3]flat.Info
	for i := range aiSkill {
		aiSkill[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               [...]string{"Opening Flourish (Press)", "Opening Flourish (Level 1)", "Opening Flourish (Level 2)"}[i],
			AttackTag:          attacks.AttackTagElementalArt,
			StrikeType:         attacks.StrikeTypeSpear,
			Element:            attributes.Geo,
			Durability:         [...]float64{50, 50, 100}[i],
			Mult:               skillDmg[i][c.TalentSkill()],
			UseDef:             true,
			HitlagFactor:       0.01,
			HitlagHaltFrames:   [...]float64{0.06 * 60, 0.09 * 60, 0.12 * 60}[i],
			CanBeDefenseHalted: true,
			At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, [...]float64{4, 6, 8}[i])),
		}
	}
	particles := func(n float64) flat.CB {
		return func(*flat.Hit) {
			if !c.StatusIsActive(partICD) {
				c.AddStatus(partICD, 0.3*60, true)
				s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
			}
		}
	}
	two, three := particles(2), particles(3)
	cd := 9 * 60
	if cons >= 1 {
		cd = 443
	}
	c.Skill = func(p flat.Params) flat.Anim {
		level := min(p["hold"], 2)
		anim := level
		if p["perfect"] == 1 {
			level, anim = 2, 0
		}
		particle := three
		if level == 0 || level == 1 && s.Rand.Float64() < 0.5 {
			particle = two
		}
		mark := skillHitmarks[anim]
		s.QueueAttack(&aiSkill[level], mark, mark, particle)
		s.AddShield(flat.Shield{
			Type:    shield.YunjinSkill,
			Owner:   c.Index,
			Target:  c.Index,
			Ele:     attributes.Geo,
			HP:      skillShieldPct[c.TalentSkill()]*c.MaxHP() + skillShieldFlat[c.TalentSkill()],
			Expires: s.F + mark,
		})
		c.SetCDWithDelay(action.ActionSkill, cd, skillCDStarts[anim])
		return flat.AbilAnim(skillFrames[anim], skillFrames[anim][action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Cliffbreaker's Banner",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   200,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       burstDmg[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	c2 := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += .15
		}
	}
	var c6 []flat.StatMod
	for i := range s.Ref.Player.Chars() {
		c6 = append(c6, flat.StatMod{Key: c6K, Dur: 12 * 60, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
			if st.left[i] == 0 || !s.StartsNormal() {
				return 0
			}
			return .12
		}})
	}
	banner := flat.Fn(func(int) {
		s.QueueAttack(&aiBurst, 0, 0)
		for i, x := range s.Chars {
			st.left[i] = 30
			x.AddStatus(q, 720, true)
		}
		for i, x := range s.Chars {
			if cons >= 2 {
				x.AddAttackMod(c2K, 12*60, true, c2)
			}
			if cons >= 6 {
				x.AddStatMod(c6[i])
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.DeleteStatus(q) // hers only
		for _, x := range s.Chars {
			x.DeleteAttackMod(c2K)
			x.DeleteStatMod(c6K)
		}
		c.QueueTask(banner, 0, burstHitmark)
		c.ConsumeEnergy(4)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	return func() {
		buff := burstBuff[c.TalentBurst()]
		if asc >= 4 {
			elements := map[attributes.Element]bool{}
			for _, x := range s.Chars {
				elements[x.Base.Element] = true
			}
			a4 := 0.025 * float64(len(elements))
			if len(elements) == 4 {
				a4 = 0.115
			}
			buff += a4
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal || st.left[h.ActorIndex] == 0 || !s.Chars[h.ActorIndex].StatusIsActive(q) {
				return
			}
			h.FlatDmg += c.TotalDef() * buff
			st.left[h.ActorIndex]--
		})
		if cons >= 4 {
			def := flat.StatMod{Key: s.Key("yunjin-c4"), Dur: 12 * 60, Hitlag: true, Stat: attributes.DEFP, Val: .2}
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == c.Index {
					c.AddStatMod(def)
				}
			}, flat.CrystallizeCryo, flat.CrystallizeElectro, flat.CrystallizePyro, flat.CrystallizeHydro, flat.LunarCrystallize)
		}
	}
}
