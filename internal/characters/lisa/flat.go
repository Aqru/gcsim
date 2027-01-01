package lisa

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

func init() { flat.RegisterChar(keys.Lisa, newFlat, "5e91da7a3dcab41f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 5, 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		c6    int
		casts int
		arcs  int // how many the last tick had
		snaps [4]attributes.Stats // of the last bursts: with a shorter cooldown two go on at once
	}{})
	var (
		stacks  = s.EnemyTag(s.Key(conductiveTag))
		partICD = s.Key(particleICDKey)
		a4      = s.Key("lisa-a4")
		burstK  = s.PublicStatus("lisaburst")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("lisa %v[%v]", a, k)
			}
		}
		if a == action.ActionBurst && cons >= 4 {
			s.NoOddGadgets("lisa's burst")
		}
	}
	c.Invalid = func(a action.Action) error {
		if _, last := s.LastAction(); a == action.ActionCharge && last == action.ActionAttack && s.ActiveChar().NormalCounter == 0 {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	within := func(r float64) bool {
		return s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, r))
	}
	charged := func(*flat.Hit) { *stacks = min(*stacks+1, 3) }

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	near := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagLisaElectro,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         near,
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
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
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 1}, 10, 40)),
	}
	var a1 flat.CB
	if asc >= 1 {
		a1 = charged
	}
	short := make([]int, len(chargeFrames))
	for i, x := range chargeFrames {
		short[i] = x - 14
	}
	c.Charge = func(flat.Params) flat.Anim {
		fr, hit := chargeFrames, chargeHitmark
		if x := s.State(); x == action.NormalAttackState || x == action.SkillState && s.LastParams()["hold"] != 0 {
			fr, hit = short, chargeHitmark-14
		}
		s.QueueAttack(&aiCharge, hit, hit, a1)
		return flat.AbilAnim(fr, hit, action.ChargeAttackState)
	}

	// skill
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       skillPressAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagLisaElectro,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillPress[c.TalentSkill()],
		At:         near,
	}
	aiHold := aiPress
	aiHold.Abil, aiHold.ICDTag = skillHoldAbil, attacks.ICDTagNone
	aiHold.Durability, aiHold.Mult = 50, 0
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.2))
	pressed := func(h *flat.Hit) {
		if s.Active() == c.Index {
			charged(h)
		}
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, true)
			s.QueueParticle(5, attributes.Electro, c.ParticleDelay)
		}
	}
	c1Energy := flat.Fn(func(int) { c.AddEnergy(2) })
	var c1 flat.CB
	if cons >= 1 {
		c1 = func(*flat.Hit) { c.QueueTask(c1Energy, 0, 0.4*60) }
	}
	c2 := flat.StatMod{Key: s.Key("lisa-c2"), Dur: 126, Stat: attributes.DEFP, Val: 0.25}
	reach := within(10)
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] != 1 {
			s.QueueAttack(&aiPress, 0, skillPressHitmark, pressed)
			c.SetCDWithDelay(action.ActionSkill, 60, 17)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
		}
		if cons >= 2 {
			c.AddStatMod(c2)
		}
		if reach {
			s.QueueAttack(&aiHold, 0, skillHoldHitmark, c1, particle)
		}
		c.SetCDWithDelay(action.ActionSkill, 960, 114)
		return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiZap := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lightning Rose (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Mult:       0.1,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7)),
	}
	aiTick := aiZap
	aiTick.Abil, aiTick.ICDTag = "Lightning Rose (Tick)", attacks.ICDTagElementalBurst
	aiTick.Durability, aiTick.Mult = 25, burst[c.TalentBurst()]
	aiTick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1))
	shred := func(*flat.Hit) {
		if asc >= 4 {
			s.AddDefMod(a4, 600, -0.15)
		}
	}
	inBurst := within(7)
	snap := flat.Fn(func(cast int) {
		ai := aiTick
		c.Snapshot(&ai, &st.snaps[cast])
	})
	tick := flat.Fn(func(cast int) {
		if inBurst {
			s.Rand.Intn(1) // which enemy
			s.QueueAttackWithSnap(&aiTick, &st.snaps[cast], c.Base.Level, 0, shred)
		}
	})
	if cons >= 4 { // it strikes up to two dendro cores too
		const first = 1 << 8 // the first tick of a cast
		area := info.NewCircle(s.Player().Pos(), 7, info.DefaultDirection(), 360)
		var around [8]flat.Info
		for i := range around {
			around[i] = aiTick
			around[i].At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1))
		}
		struck := flat.Keep(s, new(int))
		tick = func(x int) {
			enemies := 0
			if inBurst {
				s.Rand.Perm(1)
				enemies = 1
			}
			var cores []info.Point
			s.Cores(func(_ int, body *info.Circle) {
				if area.PointInShape(body.Pos()) {
					cores = append(cores, body.Pos())
				}
			})
			var order []int
			if len(cores) > 0 {
				order = s.Rand.Perm(len(cores))
				order = order[:min(len(order), 3-enemies)]
			}
			n := 0
			switch enemies + len(order) {
			case 0:
			case 1:
				n = 1
			case 2:
				n = 2
				if p := s.Rand.Float64(); p < 0.15 || x&first != 0 && p < 0.6 {
					n = 1
				}
			default:
				p := s.Rand.Float64()
				one, two := 0.0, 0.0 // the chances of one arc and of no more than two
				switch {
				case x&first != 0:
					one, two = 0.55, 1
				case st.arcs == 1:
					one, two = 0.2, 0.7
				case st.arcs == 2:
					one, two = 0.25, 0.75
				case st.arcs == 3:
					one, two = 0.5, 1
				default:
					one, two = -1, -1
				}
				switch {
				case one < 0:
				case p < one:
					n = 1
				case p < two:
					n = 2
				default:
					n = 3
				}
			}
			st.arcs = n
			if n == 0 {
				return
			}
			if enemies > 0 {
				s.QueueAttackWithSnap(&aiTick, &st.snaps[x&^first], c.Base.Level, 0, shred)
			}
			for i := range min(n-enemies, len(order)) {
				ai := &around[*struck%len(around)]
				*struck++
				s.MovePattern(ai.At, cores[order[i]])
				s.QueueAttackWithSnap(ai, &st.snaps[x&^first], c.Base.Level, 0, shred)
			}
		}
	}
	firstTick := 0
	if cons >= 4 {
		firstTick = 1 << 8
	}
	status := flat.Fn(func(int) { s.StatusAdd(burstK, 119+900) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiZap, burstHitmark, burstHitmark)
		st.casts++
		cast := st.casts % len(st.snaps)
		s.After(snap, cast, burstHitmark-1)
		for i := 0; i < 15*60; i += 30 {
			if i == 0 {
				s.After(tick, cast|firstTick, 119)
				continue
			}
			s.After(tick, cast, i+119)
		}
		s.After(status, 0, burstHitmark)
		c.ConsumeEnergy(63)
		c.SetCDWithDelay(action.ActionBurst, 1200, 53)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.Abil == skillHoldAbil {
				h.Mult = skillHold[*stacks][c.TalentSkill()]
				*stacks = 0
			}
		})
		if cons >= 6 {
			reach := within(5)
			s.OnSwap(func(_, next int) {
				if s.F < st.c6 && st.c6 != 0 || next != c.Index {
					return
				}
				if reach {
					*stacks = 3
				}
				st.c6 = s.F + 300
			})
		}
	}
}
