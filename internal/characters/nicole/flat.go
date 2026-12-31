package nicole

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Nicole, newFlat, "5ae29065f814d1cf") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 8, 5
	cons, asc := c.Cons, c.Base.Ascension
	hex := c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2
	st := flat.Keep(s, &struct {
		projections  int
		a1Src        int
		buff, speed  float64
		c2Src, c4Num [info.MaxChars]int
	}{})
	var (
		partICD = s.Key(particleICDKey)
		buffK   = s.Key(skillBuffKey)
		burstK  = s.Key(burstKey)
		projICD = s.Key(burstICDKey)
		a1K     = s.Key(a1Key)
		c1ICD   = s.Key(c1ICDKey)
		c2K     = s.Key(c2Key)
		c4K     = s.Key(c4Key)
		c4ICD   = s.Key(c4ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("nicole %v[%v]", a, k)
		}
	}
	c.Fields = map[string]func() int{"projections": func() int {
		if !c.StatusIsActive(burstK) {
			return 0
		}
		return st.projections
	}}

	// attack
	var normals [normalHitNum]flat.Info
	afterNormal := [normalHitNum]map[int]func(action.Action) int{}
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Pyro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
		}
		if n == 0 {
			normals[n].At = s.Pattern(combat.NewBoxHitOnTarget(s.Target(), attackOffsets[n], attackHitboxes[n][0], attackHitboxes[n][1]))
		} else {
			normals[n].At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), attackOffsets[n], attackHitboxes[n][0]))
		}
		afterNormal[n] = map[int]func(action.Action) int{}
		for _, w := range []int{3, 7} {
			afterNormal[n][w] = func(next action.Action) int { return frames.AtkSpdAdjust(attackFrames[n][next], st.speed) + w }
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n, windup := c.NormalCounter, 0
		switch s.State() {
		case action.NormalAttackState:
			if n == 0 {
				windup = 7
			}
		case action.ChargeAttackState:
			windup = 3
		}
		at := attackHitmarks[n] + windup
		s.QueueAttack(&normals[n], at, at)
		a := c.NormalAnim(attackFrames, at)
		if windup != 0 {
			st.speed = a.AtkSpd
			a.Frames, a.Fn = nil, afterNormal[n][windup]
			a.Length += windup
		}
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := normals[0]
	aiCharge.Abil, aiCharge.AttackTag, aiCharge.ICDTag = "Charge", attacks.AttackTagExtra, attacks.ICDTagNone
	aiCharge.Mult = charge[c.TalentAttack()]
	aiCharge.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3))
	chargeHit := flat.Fn(func(int) { s.QueueAttack(&aiCharge, 0, 0) })
	chargeIdle := func(next action.Action) int { return chargeFrames[next] - 2 }
	c.Charge = func(flat.Params) flat.Anim {
		s.After(chargeHit, 0, chargeHitmark)
		a := flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump], action.ChargeAttackState)
		if s.State() == action.Idle {
			a.Frames, a.Fn = nil, chargeIdle
			a.Length -= 2
			a.CanQueue -= 2
		}
		return a
	}

	// a1 and what comes with it
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	var c2Shred [info.MaxChars]flat.Key
	for i, x := range s.Chars {
		c2Shred[i] = s.Key("nicole-c2-" + x.Base.Element.String())
	}
	var c2Tick flat.Fn
	c2Tick = func(arg int) {
		x, src := s.Chars[arg&7], arg>>3
		if !x.StatModIsActive(a1K) || st.c2Src[x.Index] != src {
			return
		}
		if near {
			s.AddResistMod(c2Shred[x.Index], 60, x.Base.Element, -0.25)
		}
		s.After(c2Tick, arg, 0.3*60)
	}
	var upgrade func(x *flat.Char, dur int)
	upgrade = func(x *flat.Char, dur int) {
		if d := x.ModDuration(buffK); dur < 0 {
			dur = d
		} else {
			dur = min(dur, d)
		}
		if dur == 0 {
			return
		}
		x.AddStatMod(flat.StatMod{Key: a1K, Dur: dur, Stat: attributes.ATK, Val: 300})
		if cons >= 2 && x.StatModIsActive(a1K) {
			st.c2Src[x.Index] = s.F
			c2Tick(s.F<<3 | x.Index)
		}
		if cons >= 4 && !x.StatusIsActive(c4ICD) {
			x.AddStatus(c4ICD, 16*60, true)
			x.AddStatus(c4K, 20*60, true)
			st.c4Num[x.Index] = 8
		}
		if cons >= 6 && x == c {
			for _, y := range s.Chars {
				if y != c {
					upgrade(y, -1)
				}
			}
		}
	}
	a1Later := flat.Fn(func(arg int) {
		if st.a1Src == arg>>3 {
			upgrade(s.Chars[arg&7], -1)
		}
	})

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.5*60, true)
			s.QueueParticle(5, attributes.Pyro, c.ParticleDelay)
		}
	}
	aiSkill := aiCharge
	aiSkill.Abil, aiSkill.AttackTag, aiSkill.Mult = "Revelation: Uncreated Light", attacks.AttackTagElementalArt, skill[c.TalentSkill()]
	aiSkill.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	give := flat.Fn(func(int) {
		s.AddShield(flat.Shield{
			Type:    shield.NicoleSkill,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Pyro,
			HP:      skillShieldAtk[c.TalentSkill()]*c.TotalAtk() + skillShieldFlat[c.TalentSkill()],
			Expires: s.F + 20*60,
		})
		st.buff = min(c.NonExtraAtk()*skillBuffRatio[c.TalentSkill()], skillBuffMax[c.TalentSkill()])
		for _, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: buffK, Dur: skillDur, Stat: attributes.ATK, Extra: true, Val: st.buff})
			if cons >= 2 {
				for _, y := range s.Chars {
					y.AddStatMod(flat.StatMod{Key: c2K, Dur: skillDur, Stat: attributes.ATK, Val: 300})
				}
			}
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		for _, x := range s.Chars {
			x.DeleteStatMod(buffK)
			if asc >= 1 {
				x.DeleteStatMod(a1K)
			}
			if cons >= 2 {
				x.DeleteStatMod(c2K)
			}
		}
		c.QueueTask(give, 0, skillHitmark-1)
		c.SetCD(action.ActionSkill, 16*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := aiSkill
	aiBurst.Abil, aiBurst.AttackTag, aiBurst.Mult = "Revelation: Ladder of Divine Ascent", attacks.AttackTagElementalBurst, burstInitial[c.TalentBurst()]
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.5))
	burstOn := flat.Fn(func(int) {
		st.projections = 0
		c.AddStatus(burstK, 20*60, true)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.DeleteStatus(burstK)
		c.ConsumeEnergy(12)
		c.SetCD(action.ActionBurst, 15*60)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.QueueTask(burstOn, 0, burstHitmark+1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	var projections [2][info.MaxChars]flat.Info
	target := s.Target().(*enemy.Enemy)
	for i, x := range s.Chars {
		ai := flat.Info{
			ActorIndex: i,
			Abil:       "Arcane Projection",
			AttackTag:  attacks.AttackTagNone,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    x.Base.Element,
			Mult:       burstProjection[c.TalentBurst()],
		}
		at, ok := projectionHitbox[x.Base.Key]
		if !ok {
			at = defaultHitBox
		}
		ai.At = s.Pattern(at(target))
		projections[0][i] = ai
		ai.Abil, ai.Mult = "Arcane Projection: Unity", 6
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4.5))
		projections[1][i] = ai
	}
	project := flat.Fn(func(arg int) {
		i := arg & 7
		ai := projections[arg>>3][i]
		if hex && s.Chars[i].Ref.IsHexerei {
			ai.FlatDmg = c.TotalAtk() * 3
		}
		s.QueueAttack(&ai, 0, 0)
	})

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.ActorIndex != s.Active() || st.projections >= 4 || !c.StatusIsActive(burstK) || c.StatusIsActive(projICD) {
				return
			}
			c.AddStatus(projICD, 3*60, true)
			st.projections++
			s.After(project, h.ActorIndex, projectionHitmark)
		})
		if asc >= 1 {
			s.OnSwap(func(prev, next int) {
				if prev != c.Index && cons < 6 {
					s.Chars[prev].DeleteStatMod(a1K)
				}
				st.a1Src = s.F
				if next == c.Index {
					return
				}
				delay := 3 * 60
				if s.Chars[next].Ref.IsHexerei {
					delay = 0
				}
				c.QueueTask(a1Later, s.F<<3|next, delay)
			})
		}
		if asc >= 4 {
			dur := 8 * 60
			if cons >= 6 {
				dur = -1
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() {
					return
				}
				switch h.Element {
				case attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo, attributes.Anemo, attributes.Geo, attributes.Dendro:
					upgrade(c, dur)
				}
			})
		}
		if cons >= 1 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() || c.StatusIsActive(c1ICD) {
					return
				}
				c.AddStatus(c1ICD, 6*60, true)
				s.After(project, 1<<3|h.ActorIndex, projectionHitmark)
			})
		}
		if cons >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
					attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				default:
					return
				}
				n := &st.c4Num[h.ActorIndex]
				if *n <= 0 || !s.Chars[h.ActorIndex].StatusIsActive(c4K) {
					return
				}
				*n--
				h.FlatDmg += 0.7 * c.TotalAtk()
			})
		}
		if cons >= 6 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if s.Chars[h.ActorIndex].StatModIsActive(a1K) {
					h.IgnoreDefPercent += 0.4
				}
			})
		}
	}
}
