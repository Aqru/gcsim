package heizou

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

func init() { flat.RegisterChar(keys.ShikanoinHeizou, newFlat, "b172d9902eb18941") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ stacks int }{})
	partICD := s.Key(particleICDKey)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("heizou %v[%v]", a, k)
			}
		}
	}
	c.Fields = map[string]func() int{"declension": func() int { return st.stacks }}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge {
			return 25
		}
		return -1
	}
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && c.NormalCounter == 0 {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	addStack := flat.Fn(func(int) { st.stacks = min(st.stacks+1, 4) })

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		at := s.Pattern(ap)
		for i := range attackHits[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeDefault,
				Element:            attributes.Anemo,
				Durability:         25,
				Mult:               attack[n][i][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at,
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range normals[n] {
			s.QueueAttack(&normals[n][i], marks[i], marks[i])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Charge Attack",
		AttackTag:        attacks.AttackTagExtra,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		Durability:       25,
		Mult:             charge[c.TalentAttack()],
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.09 * 60,
		At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1.2}, 2.8, 3.6)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	var strikes [5]flat.Info // by stacks
	for i := range strikes {
		offset, width, height := -0.3, 3.0, 5.0
		strikes[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             "Heartstopper Strike",
			AttackTag:        attacks.AttackTagElementalArt,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Anemo,
			Durability:       50,
			Mult:             skill[c.TalentSkill()] + float64(i)*decBonus[c.TalentSkill()],
			HitlagFactor:     0.01,
			HitlagHaltFrames: skillHitlagHaltFrame * 60,
		}
		switch i {
		case 0:
			offset = -0.4
		case 4:
			strikes[i].Abil = "Heartstopper Strike (Max Stacks)"
			strikes[i].Mult += convicBonus[c.TalentSkill()]
			strikes[i].HitlagHaltFrames = skillHitlagMaxStackHaltFrame * 60
			width, height = width+1, height+1
		}
		strikes[i].At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: offset}, width, height))
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, true)
		count := 2.0
		switch st.stacks {
		case 2, 3:
			if s.Rand.Float64() < .5 {
				count = 3
			}
		case 4:
			count = 3
		}
		s.QueueParticle(count, attributes.Anemo, c.ParticleDelay)
	}
	em := flat.StatMod{Key: s.Key("heizou-a4"), Dur: 60 * 10, Hitlag: true, Stat: attributes.EM, Val: 80}
	onStrike := func(*flat.Hit) {
		st.stacks = 0
		if asc < 4 {
			return
		}
		for i, x := range s.Chars {
			if i != c.Index {
				x.AddStatMod(em)
			}
		}
	}
	strike := flat.Fn(func(int) {
		var snap attributes.Stats
		ai := strikes[st.stacks]
		c.Snapshot(&ai, &snap)
		if cons >= 6 {
			snap[attributes.CR] += 0.04 * float64(st.stacks)
			if st.stacks == 4 {
				snap[attributes.CD] += 0.32
			}
		}
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, skillHitmark-skillCDStart, particle, onStrike)
		c.SetCD(action.ActionSkill, 10*60)
	})
	release := func(delay int) flat.Anim {
		return flat.Anim{
			Fn:       func(next action.Action) int { return delay + skillEndFrames[next] + skillHitmark },
			Length:   delay + skillEndFrames[action.InvalidAction] + skillHitmark,
			CanQueue: delay + skillEndFrames[action.ActionSwap] + skillHitmark,
			State:    action.SkillState,
		}
	}
	const perStack = 45
	press, full := release(0), release(holdAtFullStacksPenalty)
	var holds [5]flat.Anim // by stacks to charge
	for i := range holds {
		holds[i] = release(perStack * i)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] == 0 {
			s.After(strike, 0, skillCDStart)
			return press
		}
		n := 4 - st.stacks
		if n == 0 {
			s.After(strike, 0, skillCDStart+holdAtFullStacksPenalty)
			return full
		}
		for i := 1; i <= n; i++ {
			s.After(addStack, 0, perStack*i)
		}
		s.After(strike, 0, skillCDStart+perStack*n)
		return holds[n]
	}

	// burst
	slug := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 6))
	aiCheck := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Windmuster Iris (Aura check)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		NoImpulse:  true,
		At:         slug,
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fudou Style Vacuum Slugger",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         slug,
	}
	var irises []flat.Info
	for _, ele := range []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo} {
		irises = append(irises, flat.Info{
			ActorIndex: c.Index,
			Abil:       "Windmuster Iris",
			AttackTag:  attacks.AttackTagElementalBurst,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    ele,
			Durability: 25,
			Mult:       burstIris[c.TalentBurst()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.5)),
		})
	}
	iris := func(*flat.Hit) { // one enemy, one iris
		for i := range irises {
			if !s.AuraContains(irises[i].Element) {
				continue
			}
			if cons >= 4 {
				c.AddEnergy(9)
			}
			s.QueueAttack(&irises[i], 0, 40)
			return
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCheck, burstHitmark, burstHitmark, iris)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, 12*60)
		c.ConsumeEnergy(3)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			icd := s.Key("heizou-a1-icd")
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlCryo,
					attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
					c.AddStatus(icd, 6, true)
					addStack(0)
				}
			})
		}
		s.UtilityDash(c)
		if cons >= 1 {
			icd := s.Key("heizou-c1-icd")
			speed := flat.StatMod{Key: s.Key("heizou-c1"), Dur: 300, Hitlag: true, Stat: attributes.AtkSpd, Val: .15}
			s.OnSwap(func(_, next int) {
				if next != c.Index || c.StatusIsActive(icd) {
					return
				}
				c.AddStatMod(speed)
				addStack(0)
				c.AddStatus(icd, 600, true)
			})
		}
	}
}
