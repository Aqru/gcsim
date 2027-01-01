package sayu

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

func init() { flat.RegisterChar(keys.Sayu, newFlat, "29fd2a64aa9c9519") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 24
	cons, asc := c.Cons, c.Base.Ascension
	const casts = 4 // of the burst that may overlap
	type daruma struct {
		snap       attributes.Stats
		flat, heal float64
	}
	st := flat.Keep(s, &struct {
		until  int // the end of the skill
		absorb attributes.Element
		tag    attacks.ICDTag
		c2     float64
		snap   attributes.Stats
		roll   attributes.Stats
		ai     flat.Info
		bursts int
		d      [casts]daruma
	}{until: -1, absorb: attributes.NoElement})
	var (
		a1ICD   = s.Key(a1ICDKey)
		kickICD = s.Key(kickParticleICDKey)
		rollICD = s.Key(rollParticleICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "short_hold" {
				flat.Refuse("sayu %v[%v]", a, k)
			}
		}
		if a == action.ActionCharge {
			flat.Refuse("sayu charge")
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			box := attackHitboxes[n][i]
			at := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n][i]}, box[0])
			if len(box) == 2 {
				at = combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n][i]}, box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(at),
			})
		}
	}
	strike := flat.Fn(func(arg int) { s.QueueAttack(&normals[arg>>4][arg&15], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := 0
		for i := range normals[n] {
			m = attackHitmarks[n][i]
			c.QueueTask(strike, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// skill
	particles := func(icd flat.Key, dur int, num float64) flat.CB {
		return func(*flat.Hit) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, dur, true)
			s.QueueParticle(num, attributes.Anemo, c.ParticleDelay)
		}
	}
	onKick, onRoll := particles(kickICD, 0.5*60, 2), particles(rollICD, 3*60, 1)
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fuufuu Windwheel (DoT Press)",
		AttackTag:  attacks.AttackTagElementalArtHold,
		ICDTag:     attacks.ICDTagElementalArtAnemo,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skillPress[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiRoll := aiPress
	aiRoll.Abil = "Fuufuu Windwheel (DoT Hold)"
	aiRoll.HitlagHaltFrames, aiRoll.HitlagFactor, aiRoll.IsDeployable = 0.01*60, 0.05, true
	aiKick := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Fuufuu Whirlwind (Kick Press)",
		AttackTag:        attacks.AttackTagElementalArt,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		Durability:       25,
		Mult:             skillPressEnd[c.TalentSkill()],
		HitlagHaltFrames: 0.02 * 60,
		HitlagFactor:     0.05,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 2.5)),
	}
	aiHoldKick := aiKick
	aiHoldKick.Abil = "Fuufuu Whirlwind (Kick Hold)"
	aiHoldKick.Mult = skillHoldEnd[c.TalentSkill()]
	aiHoldKick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 3))
	area := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1.2))
	var look flat.Fn
	look = func(left int) {
		if left == 0 {
			return
		}
		st.absorb = s.Absorb(area, attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo)
		switch st.absorb {
		case attributes.Pyro:
			st.tag = attacks.ICDTagElementalArtPyro
		case attributes.Hydro:
			st.tag = attacks.ICDTagElementalArtHydro
		case attributes.Electro:
			st.tag = attacks.ICDTagElementalArtElectro
		case attributes.Cryo:
			st.tag = attacks.ICDTagElementalArtCryo
		default:
			s.After(look, left-1, 12)
		}
	}
	roll := flat.Fn(func(int) {
		s.QueueAttackWithSnap(&aiRoll, &st.roll, c.Base.Level, 0, onRoll)
		if cons >= 2 && st.c2 < 0.66 {
			st.c2 += 0.033
		}
	})
	// begin rolls for a while and kicks
	begin := func(duration, looks, kick int) {
		st.until = s.F + kick
		st.c2 = 0
		st.absorb = attributes.NoElement
		st.tag = attacks.ICDTagNone
		st.ai = aiRoll
		c.Snapshot(&st.ai, &st.roll)
		s.After(look, looks, 18+12)
		for i := 0; i <= duration; i += 30 {
			s.After(roll, 0, 18+i)
		}
		s.QueueAttack(&aiHoldKick, 0, kick, onKick)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if p["short_hold"] != 0 {
			begin(0, 1, skillShortHoldKickHitmark)
			c.SetCDWithDelay(action.ActionSkill, 372, skillShortHoldCDStart)
			return flat.AbilAnim(skillShortHoldFrames, skillShortHoldFrames[action.ActionSwap], action.SkillState)
		}
		if hold := min(p["hold"], 600); hold > 0 {
			less := hold - 600
			begin(hold, hold/12, skillHoldKickHitmark+less)
			c.SetCDWithDelay(action.ActionSkill, int(6*60+float64(hold)*0.5), skillHoldCDStart+less+2)
			a := flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionSwap]+less, action.SkillState)
			a.Frames, a.Fn = nil, func(next action.Action) int { return skillHoldFrames[next] + less }
			a.Length += less
			return a
		}
		st.c2 = 0.033
		s.QueueAttack(&aiPress, 0, skillPressDoTHitmark)
		s.QueueAttack(&aiKick, 0, skillPressKickHitmark, onKick)
		c.SetCDWithDelay(action.ActionSkill, 6*60, skillPressCDStart)
		return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
	}
	aiRollEle := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fuufuu Windwheel Elemental (Elemental DoT Hold)",
		AttackTag:  attacks.AttackTagElementalArtHold,
		StrikeType: attacks.StrikeTypeDefault,
		Durability: 25,
		Mult:       skillAbsorb[c.TalentSkill()],
	}
	aiKickEle := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fuufuu Whirlwind Elemental (Elemental Kick Hold)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Durability: 25,
		Mult:       skillAbsorbEnd[c.TalentSkill()],
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Yoohoo Art: Mujina Flurry",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		Durability:       25,
		Mult:             burst[c.TalentBurst()],
		HitlagFactor:     0.05,
		HitlagHaltFrames: 0.02 * 60,
	}
	burstArea := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 10)
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(burstArea.Shape.Pos(), nil, 4.5))
	near := s.Ref.Combat.ClosestEnemyWithinArea(burstArea, nil) != nil
	radius := 1.0
	if asc >= 4 {
		radius = 3.5
	}
	aiDaruma := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Muji-Muji Daruma",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstSkill[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, radius)),
	}
	tick := flat.Fn(func(i int) {
		d := &st.d[i]
		needHeal := cons >= 1 || s.ActiveChar().HPRatio() <= 0.7
		if near && (!needHeal || cons >= 1) {
			ai := aiDaruma
			ai.FlatDmg = d.flat
			s.QueueAttackWithSnap(&ai, &d.snap, c.Base.Level, 0)
		}
		if needHeal {
			s.Heal(c.Index, s.Active(), d.heal, d.snap[attributes.Heal])
		}
	})
	ticks := flat.Fn(func(i int) {
		for f := 145 - tickTaskDelay; f <= 145+540-tickTaskDelay; f += 90 {
			s.After(tick, i, f)
		}
	})
	lvl := c.TalentBurst()
	c.Burst = func(flat.Params) flat.Anim {
		st.ai = aiBurst
		c.Snapshot(&st.ai, &st.snap)
		s.QueueAttackWithSnap(&st.ai, &st.snap, c.Base.Level, burstHitmark)
		s.Heal(c.Index, -1, initHealFlat[lvl]+st.snap.TotalATK()*initHealPP[lvl], st.snap[attributes.Heal])

		i := st.bursts % casts
		st.bursts++
		d := &st.d[i]
		st.ai = aiDaruma
		c.Snapshot(&st.ai, &d.snap)
		atk := d.snap.TotalATK()
		d.flat, d.heal = 0, burstHealFlat[lvl]+atk*burstHealPP[lvl]
		if cons >= 6 {
			d.flat += atk * min(d.snap[attributes.EM]*0.002, 4.0)
			d.heal += min(d.snap[attributes.EM]*3, 6000)
		}
		c.QueueTask(ticks, i, tickTaskDelay)
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(a1ICD) {
					return
				}
				c.AddStatus(a1ICD, 120, true)
				if cons >= 4 {
					c.AddEnergy(1.2)
				}
				s.Heal(c.Index, -1, 300+c.Stat(attributes.EM)*1.2, c.Stat(attributes.Heal))
			}, flat.SwirlCryo, flat.StellarSwirl, flat.SwirlElectro, flat.SwirlHydro, flat.SwirlPyro)
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.ActorIndex != c.Index || h.Element != attributes.Anemo || st.absorb == attributes.NoElement || s.F > st.until {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagElementalArtHold:
				ai := aiRollEle
				ai.ICDTag, ai.Element = st.tag, st.absorb
				s.QueueAttack(&ai, 1, 1)
			case attacks.AttackTagElementalArt:
				ai := aiKickEle
				ai.Element = st.absorb
				s.QueueAttack(&ai, 1, 1)
			}
		})
		if cons >= 2 {
			c.AddAttackMod(s.Key("sayu-c2"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt {
					h.Stats[attributes.DmgP] += st.c2
				}
			})
		}
	}
}
