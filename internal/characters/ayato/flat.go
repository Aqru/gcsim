package ayato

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

func init() { flat.RegisterChar(keys.KamisatoAyato, newFlat, "22c43e9063e21883") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	const kankas = 3
	stacksMax := 4
	if cons >= 2 {
		stacksMax = 5
	}
	st := flat.Keep(s, &struct {
		stacks int
		c6     bool
		burst  int
		snaps  [4]attributes.Stats // of the last bursts
		drops  int
	}{})
	var (
		kanka   = s.Key(skillBuffKey)
		partICD = s.Key(particleICDKey)
		mark    = s.Key(burstMarkKey)
		buff    = s.Key("ayato-burst")
		errCA   = errors.New("charged attack called in skill state")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "illusion_delay" {
				flat.Refuse("ayato %v[%v=%v]", a, k, v)
			}
		}
	}
	c.N0 = func() {
		c.N0Xingqiu = 15
		if c.StatusIsActive(kanka) {
			c.N0Xingqiu = 17
		}
	}
	perStack := skillpp[c.TalentSkill()]
	c.Infuse = func(ai *flat.Info) {
		if ai.AttackTag != attacks.AttackTagNormal && ai.AttackTag != attacks.AttackTagExtra || !c.StatusIsActive(kanka) {
			return
		}
		ai.Element = attributes.Hydro
		if ai.Abil == c6Abil {
			return
		}
		flatdmg := c.MaxHP() * perStack * float64(st.stacks)
		ai.FlatDmg += flatdmg
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n >= 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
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
				At:                 s.Pattern(ap),
			})
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })

	// attack in the skill state
	slash := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 8, 7))
	var cuts [kankas]flat.Info
	var cutFrames [][]int
	for n := range cuts {
		cuts[n] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             fmt.Sprintf("Shunsuiken %v", n),
			AttackTag:        attacks.AttackTagNormal,
			ICDTag:           attacks.ICDTagNormalAttack,
			StrikeType:       attacks.StrikeTypeSlash,
			Element:          attributes.Physical,
			Durability:       25,
			Mult:             shunsuiken[n][c.TalentSkill()],
			HitlagFactor:     0.01,
			HitlagHaltFrames: 0.03 * 60,
			At:               slash,
		}
		cutFrames = append(cutFrames, shunsuikenFrames)
	}
	aiC6 := flat.Info{
		ActorIndex:       c.Index,
		Abil:             c6Abil,
		AttackTag:        attacks.AttackTagNormal,
		StrikeType:       attacks.StrikeTypeSlash,
		Element:          attributes.Hydro,
		Durability:       25,
		Mult:             4.5,
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.03 * 60,
		IsDeployable:     true,
		At:               slash,
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1.9*60, true)
		n := 1.0
		if s.Rand.Float64() < 0.5 {
			n = 2
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	stack := func(*flat.Hit) {
		if st.stacks < stacksMax {
			st.stacks++
		}
	}
	onC6 := func(*flat.Hit) {
		if s.Active() != c.Index || !st.c6 {
			return
		}
		st.c6 = false
		for i := range 2 {
			s.QueueAttack(&aiC6, 20+i*2, 20+i*2)
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		if c.StatusIsActive(kanka) {
			var c6 flat.CB
			if st.c6 {
				c6 = onC6
			}
			s.QueueAttack(&cuts[n], 0, shunsuikenHitmark, particle, stack, c6)
			a := c.NormalAnim(cutFrames, shunsuikenHitmark)
			if c.NormalCounter++; c.NormalCounter == kankas {
				c.NormalCounter = 0
			}
			return a
		}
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
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupPoleExtraAttack,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       ca[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		if c.StatusIsActive(kanka) {
			s.Fail(errCA)
			return flat.Anim{}
		}
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}
	// the plunge under the burst of Xianyun
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	stay := func(name string, f func(flat.Params) flat.Anim) func(flat.Params) flat.Anim {
		err := errors.New("cannot use " + name + " while in skill state")
		return func(p flat.Params) flat.Anim {
			if c.StatusIsActive(kanka) {
				s.Fail(err)
				return flat.Anim{}
			}
			return f(p)
		}
	}
	c.LowPlunge, c.HighPlunge = stay("low_plunge", low), stay("high_plunge", high)

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Kamisato Art: Kyouka",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	explode := flat.Fn(func(int) {
		s.QueueAttack(&aiSkill, 0, 0)
		if asc >= 1 {
			st.stacks = stacksMax
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		if asc >= 1 {
			st.stacks = 2
		}
		s.After(explode, 0, min(max(p["illusion_delay"], 35), 360))
		c.AddStatus(kanka, 6*60, true)
		if cons >= 6 {
			st.c6 = true
		}
		c.SetCD(action.ActionSkill, 12*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Kamisato Art: Suiyuu",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
	}
	area := combat.NewCircleHitOnTarget(s.Player(), nil, 10)
	near := s.Target().IsWithinArea(area)
	onEnemy := s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2.5))
	var elsewhere [16]*flat.Pattern // more than there can be on their way
	for i := range elsewhere {
		elsewhere[i] = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2.5))
	}
	bonus := burstatkp[c.TalentBurst()]
	onNormals := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += bonus
		}
	}
	snap := flat.Fn(func(i int) {
		c.Snapshot(&aiBurst, &st.snaps[i])
	})
	tick := flat.Fn(func(i int) {
		ai := aiBurst
		if near && !s.EnemyStatusIsActive(mark) {
			s.Rand.Intn(1) // which enemy
			ai.At = onEnemy
			s.EnemyStatus(mark, 1.45*60, true)
		} else {
			ai.At = elsewhere[st.drops&15]
			st.drops++
			s.MovePattern(ai.At, info.CalcRandomPointFromCenter(area.Shape.Pos(), 1.5, 9.5, s.Rand))
		}
		s.QueueAttackWithSnap(&ai, &st.snaps[i], c.Base.Level, 38)
		s.ActiveChar().AddAttackMod(buff, 90, true, onNormals)
	})
	c4 := flat.StatMod{Key: s.Key("ayato-c4"), Dur: 15 * 60, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.15}
	c.Burst = func(flat.Params) flat.Anim {
		n := st.burst & 3
		st.burst++
		s.After(snap, n, burstStart)
		for i := 0; i < 18*60; i += 30 {
			s.After(tick, n, i+burstStart)
		}
		if cons >= 4 {
			for _, x := range s.Chars {
				x.AddStatMod(c4)
			}
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(5)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		var a4 flat.Fn
		a4 = func(int) {
			if asc < 4 || s.Active() == c.Index || c.Energy >= 40 {
				return
			}
			c.AddEnergy(2)
			s.After(a4, 0, 60)
		}
		a4(0)
		s.OnSwap(func(prev, _ int) {
			if prev != c.Index {
				return
			}
			st.stacks = 0
			c.DeleteStatus(kanka)
			s.After(a4, 0, 60)
		})
		if cons >= 1 && s.ToDeath() {
			c.AddAttackMod(s.Key("ayato-c1"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagNormal && s.EnemyHPRatio() <= 0.5 {
					h.Stats[attributes.DmgP] += 0.4
				}
			})
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key("ayato-c2"), Dur: -1, Stat: attributes.HPP, Fn: func() float64 {
				if st.stacks >= 3 {
					return 0.5
				}
				return 0
			}})
		}
	}
}
