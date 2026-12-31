package mizuki

import (
	"fmt"
	"slices"

	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.YumemizukiMizuki, newFlat, "918c5ace64754424") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	rev := c.Switch("revelation")
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	type snack struct {
		at   info.Point
		on   bool
		from int
		ai   flat.Info
		snap attributes.Stats
	}
	st := flat.Keep(s, &struct {
		particles, extensions, src, travel, skip int
		shredSrc, energy, next, touched          int
		c1EM, share, c2, c6CR, c6CD              float64
		cloud                                    flat.Info
		snap                                     attributes.Stats
		snacks                                   [16]snack
	}{})
	var (
		drift    = s.Key(dreamDrifterStateKey)
		buff     = s.Key(dreamDrifterBuffKey)
		buffICD  = s.Key(dreamDrifterBuffICDKey)
		partICD  = s.Key(skillParticleGenerationIcdKey)
		a1ICD    = s.Key(a1ICDKey)
		a4ICD    = s.Key(a4ICDKey)
		dream    = s.Key(burstKey)
		mark     = s.Key(c1Key)
		radiance = s.RadianceSwirl()
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionAttack && k == "travel" && v >= 0:
			case a == action.ActionSkill && (k == "travel" || k == "skip_ticks" && v >= 0):
			default:
				flat.Refuse("mizuki %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(drift) }
	c.Blocked = func(a action.Action) bool {
		switch a {
		case action.ActionSkill, action.ActionDash, action.ActionSwap, action.ActionBurst, action.ActionWalk:
			return false
		}
		return c.StatusIsActive(drift)
	}

	// attack
	near := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.7))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:   c.Index,
			Abil:         fmt.Sprintf("Normal %v", n),
			AttackTag:    attacks.AttackTagNormal,
			ICDTag:       attacks.ICDTagNormalAttack,
			StrikeType:   attacks.StrikeTypeDefault,
			Element:      attributes.Anemo,
			Durability:   25,
			Mult:         attack[n][c.TalentAttack()],
			HitlagFactor: 0.05,
			IsDeployable: true,
			At:           near,
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n]+travelOf(p))
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charge",
		AttackTag:    attacks.AttackTagExtra,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Anemo,
		Durability:   25,
		Mult:         charge[c.TalentAttack()],
		HitlagFactor: 0.05,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5)),
	}
	running := slices.Clone(chargeFrames)
	for i := range running {
		running[i] -= 14
	}
	c.Charge = func(flat.Params) flat.Anim {
		fr, m := running, chargeHitmark-14
		if s.State() == action.Idle {
			fr, m = chargeFrames, chargeHitmark
		}
		s.QueueAttack(&aiCharge, m, m)
		return flat.AbilAnim(fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) || st.particles <= 0 {
			return
		}
		c.AddStatus(partICD, skillParticleGenerationIcd, false)
		st.particles--
		s.QueueParticle(1, attributes.Anemo, c.ParticleDelay)
	}
	aiSkill := flat.Info{
		ActorIndex:   c.Index,
		Abil:         skillActivateDmgName,
		AttackTag:    attacks.AttackTagElementalArt,
		StrikeType:   attacks.StrikeTypeDefault,
		PoiseDMG:     skillActivatePoise,
		Element:      attributes.Anemo,
		Durability:   skillActivateDurability,
		Mult:         skill[c.TalentSkill()],
		HitlagFactor: 0.05,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, skillActivateDmgRadius)),
	}
	aiCloud := aiSkill
	aiCloud.Abil = cloudDmgName
	aiCloud.ICDTag = attacks.ICDTagElementalArt
	aiCloud.ICDGroup = attacks.ICDGroupMizukiSkill
	aiCloud.PoiseDMG = cloudPoise
	aiCloud.Mult = cloudDMG[c.TalentSkill()]
	aiCloud.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, cloudExplosionRadius))
	var cloud, shareEM, aim, shred flat.Fn
	cloud = func(src int) {
		if st.src != src || !c.StatusIsActive(drift) {
			return
		}
		if st.skip > 0 {
			c.QueueTask(cloud, src, cloudThinkInterval*st.skip)
			st.skip = 0
			return
		}
		s.QueueAttackWithSnap(&st.cloud, &st.snap, c.Base.Level, st.travel, particle)
		c.QueueTask(cloud, src, cloudHitInterval)
	}
	shareEM = func(src int) {
		if st.src == src && c.StatusIsActive(drift) {
			st.share = c.NonExtraStat(attributes.EM) * 0.1
			c.QueueTask(shareEM, src, 30)
		}
	}
	marks := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, c1Range), nil) != nil
	aim = func(src int) {
		if st.src != src || !c.StatusIsActive(drift) {
			return
		}
		st.c1EM = c.Stat(attributes.EM)
		if marks {
			s.EnemyStatus(mark, c1Duration, true)
		}
		c.QueueTask(aim, src, c1Interval)
	}
	shreds := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 20), nil) != nil
	elements := [...]attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo, attributes.Anemo}
	var res [len(elements)]flat.Key
	for i, e := range elements {
		res[i] = s.Key("mizuki-c2-" + e.String())
	}
	shred = func(src int) {
		if src != st.shredSrc || !c.StatusIsActive(drift) {
			return
		}
		if shreds {
			for i, e := range elements {
				s.AddResistMod(res[i], 60, e, -0.2)
			}
		}
		c.QueueTask(shred, src, c2ShredInterval)
	}
	cancel := func() {
		c.DeleteStatus(drift)
		st.src = -1
	}
	skillAnim := flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	c.Skill = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(drift) {
			cancel()
			return skillAnim
		}
		s.QueueAttack(&aiSkill, 0, skillHitmark, particle)
		st.particles = skillParticleGenerations
		if asc >= 1 {
			st.extensions = dreamDrifterExtensions
		}
		st.travel = cloudTravelTime
		if v, ok := p["travel"]; ok {
			st.travel = min(max(v, 0), 120)
		}
		st.skip = p["skip_ticks"]
		c.AddStatus(drift, dreamDrifterBaseDuration, true)
		st.cloud = aiCloud
		c.Snapshot(&st.cloud, &st.snap)
		st.src = s.F
		c.QueueTask(cloud, s.F, cloudFirstHit)
		if rev {
			shareEM(s.F)
		}
		if cons >= 1 {
			c.QueueTask(aim, s.F, skillHitmark+2)
		}
		if cons >= 2 && rev {
			st.shredSrc = s.F
			shred(s.F)
		}
		c.SetCDWithDelay(action.ActionSkill, skillCd, skillCdDelay)
		return skillAnim
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:   c.Index,
		Abil:         burstActivationDmgName,
		AttackTag:    attacks.AttackTagElementalBurst,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Anemo,
		Durability:   burstDurability,
		PoiseDMG:     burstPoise,
		Mult:         burstDMG[c.TalentBurst()],
		HitlagFactor: 0.05,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, burstRadius)),
	}
	aiSnack := aiBurst
	aiSnack.Abil = snackDmgName
	aiSnack.ICDTag = attacks.ICDTagElementalBurst
	aiSnack.Durability = snackDurability
	aiSnack.PoiseDMG = 0
	aiSnack.Mult = snackDMG[c.TalentBurst()]
	aiSnack.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, snackDmgRadius))
	explode := func(x *snack) {
		s.MovePattern(aiSnack.At, x.at)
		s.QueueAttackWithSnap(&x.ai, &x.snap, c.Base.Level, 0)
	}
	lowest := func() int {
		who, part := -1, 2.0
		for i, x := range s.Chars {
			if x.HP() > 0 && x != c && x.HPRatio() < part {
				who, part = i, x.HPRatio()
			}
		}
		return who
	}
	pickUp := func(x *snack) {
		a := s.ActiveChar()
		dmg := a.HP() > a.MaxHP()*snackHealTriggerHpRatio
		heal := !dmg
		if cons >= 4 {
			dmg, heal = true, true
			if rev {
				s.Heal(c.Index, lowest(), c.Stat(attributes.EM)*2.66, c.Stat(attributes.Heal))
			}
		}
		if dmg {
			explode(x)
		}
		if heal {
			bonus := c.Stat(attributes.Heal)
			if a == c {
				bonus += 1.0
			}
			s.Heal(c.Index, a.Index, c.Stat(attributes.EM)*snackHealEM[c.TalentBurst()]+snackHealFlat[c.TalentBurst()], bonus)
		}
		if cons >= 4 && st.energy > 0 {
			st.energy--
			c.AddEnergy(c4Energy)
		}
		x.on = false
	}
	body := s.Player().Shape().(*info.Circle).Radius()
	reach := snackSize*snackSizeMizukiMultiplier + body
	var touch flat.Fn
	touch = func(int) { // all of them, the oldest first
		if st.touched == s.F {
			return
		}
		st.touched = s.F
		waits := false
		for k := max(st.next-len(st.snacks), 0); k < st.next; k++ {
			x := &st.snacks[k&15]
			if !x.on || s.F < x.from {
				continue
			}
			far := x.at.Sub(s.Player().Pos()).MagnitudeSquared()
			if far > reach*reach {
				continue
			}
			// Mizuki's own arms are longer
			if c.StatusIsActive(drift) || far <= snackSize*snackSize {
				pickUp(x)
			} else {
				waits = true
			}
		}
		if waits {
			s.QueueTouchTask(touch, 0, 1)
		}
	}
	expire := flat.Fn(func(i int) {
		if x := &st.snacks[i]; x.on {
			explode(x)
			x.on = false
		}
	})
	from := (&char{Character: &tmpl.Character{Core: s.Ref}}).calculateSnackSpawnLocation()
	sign := func() float64 {
		if 0.5 < s.Rand.Float64() {
			return -1
		}
		return 1
	}
	spawn := flat.Fn(func(int) {
		i := st.next & 15
		st.next++
		x := &st.snacks[i]
		x.at = from
		x.at.Y += s.Rand.Float64() * snackSpawnLocationVariance * sign()
		x.at.X += s.Rand.Float64() * snackSpawnLocationVariance * sign()
		x.on, x.from = true, s.F+snackCantTriggerDuration
		x.ai = aiSnack
		c.Snapshot(&x.ai, &x.snap)
		s.QueueTouchTask(touch, 0, snackCantTriggerDuration)
		s.QueueGadgetTask(expire, i, snackDuration)
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.AddStatus(dream, burstDuration, false)
		if cons >= 4 {
			st.energy = c4EnergyGenerations
		}
		for i := int(snackInterval); i <= burstDuration; i += snackInterval {
			s.After(spawn, 0, burstHitmark+i)
		}
		c.ConsumeEnergy(burstEnergyDrainDelay)
		c.SetCDWithDelay(action.ActionBurst, burstCd, burstCdDelay)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		swirls := []flat.React{flat.SwirlCryo, flat.SwirlPyro, flat.SwirlHydro, flat.SwirlElectro, flat.StellarSwirl}
		// revelation
		lose := flat.Fn(func(int) { c.DeleteStatus(buff) })
		gain := flat.Fn(func(int) { c.AddStatus(buff, -1, false) })
		aiStellar := flat.Info{
			ActorIndex:       c.Index,
			Abil:             "Dreamdrifter" + stellarSwirlText,
			AttackTag:        attacks.AttackTagDirectStellarSwirl,
			StrikeType:       attacks.StrikeTypeDefault,
			PoiseDMG:         skillActivatePoise,
			Element:          attributes.Anemo,
			UseEM:            true,
			Mult:             10,
			IgnoreDefPercent: 1,
		}
		if rev {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || c.StatusIsActive(buffICD) || c.StatusIsActive(buff) {
					return
				}
				c.AddStatus(buffICD, 150, true)
				c.QueueTask(gain, 0, 15)
			}, swirls...)
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagElementalArt || h.ActorIndex != c.Index || !c.StatusIsActive(buff) {
					return
				}
				c.QueueTask(lose, 0, 15)
				h.FlatDmg += c.Stat(attributes.EM) * 10
				if c.StatusIsActive(radiance) {
					s.QueueAttack(&aiStellar, 12, 12)
				}
			})
			st.share = c.NonExtraStat(attributes.EM) * 0.1
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: s.Key(revelationShareEMKey), Dur: -1, Stat: attributes.EM, Extra: true, Fn: func() float64 {
					if c.StatusIsActive(drift) {
						return st.share
					}
					return 0
				}})
			}
		}

		for _, x := range s.Chars {
			x.AddReactBonusMod(s.Key(dreamDrifterSwirlBuffKey), -1, false, func(ai *flat.Info) float64 {
				if !c.StatusIsActive(drift) || ai.Amped || ai.Catalyzed {
					return 0
				}
				switch ai.AttackTag {
				case attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlPyro:
					return swirlDMG[c.TalentSkill()] * c.Stat(attributes.EM) * 0.01
				case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
					return stellarSwirlDMG[c.TalentSkill()] * c.Stat(attributes.EM) * 0.01
				}
				return 0
			})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && c.StatusIsActive(drift) {
				cancel()
			}
		})

		if asc >= 1 {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || !c.StatusIsActive(drift) || st.extensions <= 0 || c.StatusIsActive(a1ICD) {
					return
				}
				c.AddStatus(a1ICD, 18, true)
				c.ExtendStatus(drift, dreamDrifterDurationExtension)
				st.extensions--
			}, swirls...)
		}
		if asc >= 4 {
			a4 := flat.StatMod{Key: s.Key(a4Key), Dur: a4Duration, Hitlag: true, Stat: attributes.EM, Val: a4EMBuff}
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index || !c.StatusIsActive(drift) || c.StatusIsActive(a4ICD) {
					return
				}
				c.AddStatus(a4ICD, 18, true)
				switch h.Element {
				case attributes.Electro, attributes.Hydro, attributes.Pyro, attributes.Cryo:
					c.AddStatMod(a4)
				}
			})
		}
		if cons >= 1 {
			aiC1 := flat.Info{
				ActorIndex: c.Index,
				Abil:       "Mizuki C1 (Anemo)",
				AttackTag:  attacks.AttackTagNone,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Anemo,
				Durability: 25,
				UseEM:      true,
				Mult:       10,
			}
			aiC1Stellar := aiC1
			aiC1Stellar.Abil = "Mizuki C1" + stellarSwirlText
			aiC1Stellar.AttackTag = attacks.AttackTagDirectStellarSwirl
			aiC1Stellar.Durability = 0
			aiC1Stellar.Mult = 4
			aiC1Stellar.IgnoreDefPercent = 1
			names := map[string]string{}
			s.OnEnemyHit(func(h *flat.Hit) {
				if !s.EnemyStatusIsActive(mark) {
					return
				}
				more := c1Multiplier
				switch h.AttackTag {
				case attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlPyro:
				case attacks.AttackTagReactionStellarSwirl:
					if h.Element != attributes.Anemo {
						return
					}
					more = c1StellarMultiplier
				default:
					return
				}
				if h.FlatDmg == 0 {
					return
				}
				h.FlatDmg += more * st.c1EM
				if names[h.Abil] == "" {
					names[h.Abil] = h.Abil + " (Mizuki C1)"
				}
				h.Abil = names[h.Abil]
				s.EnemyDeleteStatus(mark)
				if c.StatusIsActive(radiance) {
					s.QueueAttack(&aiC1Stellar, 0, 0)
				} else {
					s.QueueAttack(&aiC1, 0, 0)
				}
			})
		}
		if cons >= 2 {
			var update flat.Fn
			update = func(int) {
				st.c2 = c.NonExtraStat(attributes.EM) * c2EMMultiplier
				c.QueueTask(update, 0, c2Interval)
			}
			c.QueueTask(update, 0, c2Interval)
			share := func() float64 {
				if c.StatusIsActive(drift) {
					return st.c2
				}
				return 0
			}
			for _, x := range s.Chars {
				if x == c {
					continue
				}
				for _, stat := range [...]attributes.Stat{attributes.PyroP, attributes.HydroP, attributes.ElectroP, attributes.CryoP} {
					k := c2Key
					if stat != attributes.PyroP {
						k += "-" + stat.String()
					}
					x.AddStatMod(flat.StatMod{Key: s.Key(k), Dur: -1, Stat: stat, Fn: share})
				}
			}
		}
		if cons >= 6 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if !c.StatusIsActive(drift) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlCryo, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlElectro:
					h.Stats[attributes.CR] = c6CR
					h.Stats[attributes.CD] = c6CD
				}
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionStellarSwirl && c.StatusIsActive(drift) {
					h.Stats[attributes.CR] += c6StellarCR
					h.Stats[attributes.CD] += c6StellarCD
				}
			})
			for _, x := range s.Chars {
				x.AddAttackMod(s.Key(c6Key), -1, false, func(h *flat.Hit) {
					if h.AttackTag == attacks.AttackTagDirectStellarSwirl {
						h.Stats[attributes.CR] += c6StellarCR
						h.Stats[attributes.CD] += c6StellarCD
					}
				})
			}
			if !rev {
				return
			}
			var update flat.Fn
			update = func(int) {
				excess := max(c.NonExtraStat(attributes.EM)-500, 0)
				st.c6CD = min(excess*0.0016, 0.8)
				st.c6CR = min(excess*0.0004, 0.2)
				c.QueueTask(update, 0, 30)
			}
			update(0)
			c.AddStatMod(flat.StatMod{Key: s.Key("mizuki-c6-revelation"), Dur: -1, Extra: true, Stat: attributes.CR, Fn: func() float64 { return st.c6CR }})
			c.AddStatMod(flat.StatMod{Key: s.Key("mizuki-c6-revelation-cd"), Dur: -1, Extra: true, Stat: attributes.CD, Fn: func() float64 { return st.c6CD }})
		}
	}
}
