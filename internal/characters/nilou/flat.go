package nilou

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

func init() { flat.RegisterChar(keys.Nilou, newFlat, "79c839ebe7a9f98c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		step, aura, a4Src int
		a4                float64
	}{})
	var (
		pirouette  = s.Key(pirouetteStatus)
		prayer     = s.Key(lunarPrayerStatus)
		tranquil   = s.Key(tranquilityAuraStatus)
		initialICD = s.Key(initialParticleICDKey)
		danceICD   = s.Key(pirouetteParticleICDKey)
		aeonK      = s.Key(lingeringAeonStatus)
		a1K        = s.Key(a1Status)
		a4K        = s.Key(a4Mod)
		c4K        = s.Key("nilou-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionAttack || k != "travel" || v < 0 {
				flat.Refuse("nilou %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(pirouette) }

	// a1, a4
	n := map[attributes.Element]int{}
	for _, x := range s.Ref.Player.Chars() {
		n[x.Base.Element]++
	}
	bloomTeam := n[attributes.Dendro] > 0 && n[attributes.Hydro]+n[attributes.Dendro] == len(s.Ref.Player.Chars())
	blessed := func(char int) bool { return s.Chars[char].StatusIsActive(a1K) }
	a4 := func(ai *flat.Info) float64 {
		if ai.AttackTag != attacks.AttackTagBloom || ai.ICDTag != attacks.ICDTagBountifulCoreDamage {
			return 0
		}
		return st.a4
	}
	var a4Update flat.Fn
	a4Update = func(src int) {
		if st.a4Src != src || !c.ReactBonusModIsActive(a4K) {
			return
		}
		st.a4 = min(max((c.MaxHP()-30000)*0.001*0.09, 0), 4)
		c.QueueTask(a4Update, src, 0.5*60)
	}
	a1 := func() {
		if asc < 1 || !bloomTeam {
			return
		}
		for _, x := range s.Chars {
			x.AddStatus(a1K, 30*60, true)
		}
		if asc >= 4 {
			for _, x := range s.Chars {
				x.AddReactBonusMod(a4K, 30*60, true, a4)
			}
			st.a4Src = s.F
			c.QueueTask(a4Update, s.F, 0.5*60)
		}
	}
	if asc >= 1 && bloomTeam {
		s.Bountiful = blessed
		em := flat.StatMod{Key: s.Key("nilou-a1-em"), Dur: 10 * 60, Hitlag: true, Stat: attributes.EM, Val: 100}
		s.OnReady(func() { // gcsim subscribes in the fight
			s.OnPlayerHit(func() {
				if !blessed(s.Active()) {
					return
				}
				switch s.HurtBy() {
				case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
					for _, x := range s.Chars {
						x.AddStatMod(em)
					}
				}
			})
		})
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 0 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               auto[n][c.TalentAttack()],
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			HitlagFactor:       0.01,
			CanBeDefenseHalted: attackDefHalt[n],
			At:                 s.Pattern(ap),
		}
	}

	// the dances
	c4 := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalBurst {
			h.Stats[attributes.DmgP] += 0.5
		}
	}
	c4CB := func(*flat.Hit) {
		c.AddEnergy(15)
		c.AddAttackMod(c4K, 8*60, true, c4)
	}
	danced := func(*flat.Hit) {
		if !c.StatusIsActive(danceICD) {
			c.AddStatus(danceICD, 0.1*60, true)
			s.QueueParticle(1, attributes.Hydro, c.ParticleDelay)
		}
	}
	aiAura := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Tranquility Aura",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNilouTranquilityAura,
		ICDGroup:   attacks.ICDGroupNilou,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	var aura flat.Fn
	aura = func(src int) {
		if st.aura != src || !c.StatusIsActive(tranquil) {
			return
		}
		s.QueueAttack(&aiAura, -1, 1)
		c.QueueTask(aura, src, 30)
	}
	third := flat.Fn(func(steps int) {
		a1()
		c.DeleteStatus(pirouette)
		if steps == 0 {
			c.AddStatus(prayer, 8*60, true)
			return
		}
		dur := 12 * 60
		if cons >= 1 {
			dur += 6 * 60
		}
		c.AddStatus(tranquil, dur, true)
		st.aura = s.F
		aura(s.F)
	})
	var swords, steps [normalHitNum]flat.Info
	for n := range swords {
		off, box := info.Point{Y: swordDanceOffsets[n]}, swordDanceHitboxes[n]
		at := s.Player()
		ai := flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Sword Dance %v", n),
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Hydro,
			Durability: 25,
		}
		if n == 2 {
			ai.Abil, ai.StrikeType = skillIllusionAbil, attacks.StrikeTypePierce
			at = s.Target()
		}
		ap := combat.NewCircleHit(s.Player(), at, off, box[0])
		if n == 0 {
			ap = combat.NewBoxHit(s.Player(), at, off, box[0], box[1])
		}
		ai.At = s.Pattern(ap)
		swords[n] = ai

		off, box = info.Point{X: whirlingStepsOffsets[n][0], Y: whirlingStepsOffsets[n][1]}, whirlingStepsHitboxes[n]
		ai.Abil, ai.StrikeType = fmt.Sprintf("Whirling Steps %v", n), attacks.StrikeTypeSlash
		ap = combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 {
			ai.Abil = "Water Wheel"
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		ai.At = s.Pattern(ap)
		steps[n] = ai
	}
	// step does the next step of a dance
	step := func(ai *flat.Info, mult float64, mark int) {
		ai.FlatDmg = mult * c.MaxHP()
		var energy, particle flat.CB
		if c.StatusIsActive(pirouette) {
			particle = danced
			if cons >= 4 && st.step == 2 {
				energy = c4CB
			}
		}
		s.QueueAttack(ai, mark, mark, energy, particle)
		st.step = (st.step + 1) % normalHitNum
	}
	c.Attack = func(p flat.Params) flat.Anim {
		dancing := c.StatusIsActive(pirouette)
		if !dancing && !c.StatusIsActive(prayer) {
			n := c.NormalCounter
			s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
			a := c.NormalAnim(attackFrames, attackHitmarks[n])
			c.AdvanceNormal()
			return a
		}
		n := st.step
		mark := swordDanceHitMarks[n]
		if n == 2 {
			mark += p["travel"]
		}
		step(&swords[n], swordDance[n][c.TalentSkill()], mark)
		a := c.NormalAnim(attackFrames, swordDanceFrames[n][action.ActionJump])
		a.Frames, a.Length = swordDanceFrames[n], swordDanceFrames[n][action.InvalidAction]
		if dancing && st.step == 0 {
			c.QueueTask(third, 0, delayDance)
		}
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 2.3)),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dance of Haftkarsvar",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(initialICD) {
			return
		}
		c.AddStatus(initialICD, 0.1*60, true)
		n := 1.0
		if s.Rand.Float64() < 0.5 {
			n = 2
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(pirouette) {
			n := st.step
			step(&steps[n], whirlingSteps[n][c.TalentSkill()], whirlingStepsHitMarks[n])
			if st.step == 0 {
				c.QueueTask(third, 1, delaySteps)
			}
			next := action.ActionDash
			if n == 1 {
				next = action.ActionSkill
			}
			return flat.AbilAnim(whirlingStepsFrames[n], whirlingStepsFrames[n][next], action.SkillState)
		}
		aiSkill.FlatDmg = skill[c.TalentSkill()] * c.MaxHP()
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		st.step = 0
		c.AddStatus(pirouette, 10*60, true)
		c.SetCD(action.ActionSkill, 18*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dance of Abzendegi: Distant Dreams, Listening Spring",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiAeon := aiBurst
	aiAeon.Abil, aiAeon.StrikeType, aiAeon.At = "Lingering Aeon", attacks.StrikeTypeDefault, nil
	aeon := flat.Fn(func(int) {
		aiAeon.FlatDmg = c.MaxHP() * burstAeon[c.TalentBurst()]
		s.QueueAttack(&aiAeon, 0, 0)
	})
	linger := func(*flat.Hit) {
		s.EnemyStatus(aeonK, burstAeonHitmark, false)
		s.QueueEnemyTask(aeon, 0, burstAeonHitmark)
	}
	c.Burst = func(flat.Params) flat.Anim {
		aiBurst.FlatDmg = c.MaxHP() * burst[c.TalentBurst()]
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark, linger)
		c.ConsumeEnergy(4)
		c.SetCD(action.ActionBurst, 18*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			c.DeleteStatus(pirouette)
			c.DeleteStatus(prayer)
			st.step = 0
		})
		if cons >= 1 {
			c.AddAttackMod(s.Key("nilou-c1"), -1, false, func(h *flat.Hit) {
				if h.Abil == skillIllusionAbil {
					h.Stats[attributes.DmgP] += 0.65
				}
			})
		}
		if cons >= 2 {
			hydro, dendro := s.Key("nilou-c2-hydro"), s.Key("nilou-c2-dendro")
			s.OnEnemyDamage(func(h *flat.Hit) {
				switch {
				case h.Dmg == 0 || !blessed(h.ActorIndex):
				case h.Element == attributes.Hydro:
					s.AddResistMod(hydro, 10*60, attributes.Hydro, -0.35)
				case h.AttackTag == attacks.AttackTagBloom, h.AttackTag == attacks.AttackTagDirectLunarBloom:
					s.AddResistMod(dendro, 10*60, attributes.Dendro, -0.35)
				}
			})
		}
		if cons >= 6 {
			c.AddStatMod(flat.StatMod{Key: s.Key("nilou-c6-cr"), Dur: -1, Stat: attributes.CR, Extra: true, Fn: func() float64 { return min(c.MaxHP()*0.001*0.006, 0.3) }})
			c.AddStatMod(flat.StatMod{Key: s.Key("nilou-c6-cd"), Dur: -1, Stat: attributes.CD, Extra: true, Fn: func() float64 { return min(c.MaxHP()*0.001*0.012, 0.6) }})
		}
	}
}
