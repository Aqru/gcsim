package yaemiko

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

func init() { flat.RegisterChar(keys.YaeMiko, newFlat, "b794e0d250079b5d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 90
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	c.SetNumCharges(action.ActionSkill, 3)
	cons, asc := c.Cons, c.Base.Ascension
	rev := c.Switch("revelation")
	life := kitsuneDur - skillStart
	if rev {
		life += 10 * 60
	}
	type totem struct{ id, src int }
	st := flat.Keep(s, &struct {
		k       [4]totem
		n, made int
	}{})
	var (
		totems  = s.PublicStatus(yaeTotemStatus)
		reveal  = s.Key(revelationKey)
		revICD  = s.Key(revelationICDKey)
		partICD = s.Key(particleICDKey)
		c4ICD   = s.Key(c4EnergyIcdKey)
		field   = s.PolestarField()
	)
	level := func() int {
		if st.n > 0 && cons >= 2 {
			return st.n + 1
		}
		return st.n
	}

	// the plunge under the burst of Xianyun
	talent := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[talent]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[talent]},
		Touch:   collision[talent],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 2, 8)),
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		n := c.NormalCounter
		s.QueueAttack(&normals[n], 0, attackHitmarks[n]+travel)
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [5]flat.Info
	for i := range charges {
		pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1.65 * float64(i+1)}, s.Player().Direction())
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Charge Attack",
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagExtraAttack,
			ICDGroup:   attacks.ICDGroupYaeCharged,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       charge[c.TalentAttack()],
			At:         s.Pattern(combat.NewBoxHit(s.Player(), pos, nil, 2, 2)),
		}
	}
	short := make([]int, len(chargeFrames))
	for i, x := range chargeFrames {
		short[i] = x - 14
	}
	c.Charge = func(flat.Params) flat.Anim {
		windup, fr := 0, chargeFrames
		if s.State() == action.NormalAttackState {
			windup, fr = 14, short
		}
		for i := range charges {
			s.QueueAttack(&charges[i], 0, chargeHitmark+i*9-windup)
		}
		return flat.AbilAnim(fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 2.5*60, true)
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	aiStellar := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Sesshou Sakura" + stellarConductText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		StrikeType:       attacks.StrikeTypePierce,
		Element:          attributes.Electro,
		Mult:             2,
		IgnoreDefPercent: 1,
	}
	stellar := func(*flat.Hit) { s.QueueAttack(&aiStellar, 12, 12) }
	c4Mod := flat.StatMod{Key: s.Key("yaemiko-c4"), Dur: 5 * 60, Hitlag: true, Stat: attributes.ElectroP, Val: .20}
	c4 := func(*flat.Hit) {
		if cons < 4 {
			return
		}
		for _, x := range s.Chars {
			x.AddStatMod(c4Mod)
		}
		if rev && !c.StatusIsActive(c4ICD) {
			c.AddStatus(c4ICD, 5*60, true)
			c.AddEnergy(8)
		}
	}
	radius := 12.5
	if cons >= 2 {
		radius = 20
	}
	if !s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, radius)) {
		flat.Refuse("yaemiko's totems do not reach")
	}
	aiTick := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Sesshou Sakura Tick",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 0.5)),
	}
	if cons >= 6 {
		aiTick.IgnoreDefPercent = 0.6
	}
	alive := func(id int) bool {
		for _, k := range st.k[:st.n] {
			if k.id == id {
				return true
			}
		}
		return false
	}
	var tick flat.Fn
	tick = func(id int) {
		if !alive(id) {
			return
		}
		s.Rand.Intn(1) // which enemy
		ai := aiTick
		ai.Mult = skill[level()-1][c.TalentSkill()]
		var cb flat.CB
		if c.StatusIsActive(reveal) && !c.StatusIsActive(revICD) {
			c.AddStatus(revICD, 2.5*60, true)
			c.DeleteStatus(reveal)
			ai.FlatDmg = 0.8 * c.TotalAtk()
			if c.StatusIsActive(field) {
				cb = stellar
			}
		}
		s.QueueAttack(&ai, 1, 1, particle, cb, c4)
		s.After(tick, id, 176)
	}
	popOldest := func() {
		if st.n == 0 {
			return
		}
		copy(st.k[:], st.k[1:st.n])
		st.n--
		if st.n > 0 {
			s.StatusAdd(totems, s.F-st.k[0].src+life)
		} else {
			s.StatusDelete(totems)
		}
	}
	over := flat.Fn(func(id int) {
		if alive(id) {
			popOldest()
		}
	})
	aiA1 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Yae A1",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Mult:       0.4,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.5)),
	}
	aiA1Stellar := aiA1
	aiA1Stellar.AttackTag = attacks.AttackTagDirectStellarConduct
	aiA1Stellar.Abil += stellarConductText
	aiA1Stellar.IgnoreDefPercent = 1
	aiA1Stellar.Mult = 0.5
	place := flat.Fn(func(int) {
		st.made++
		id := st.made
		s.After(tick, id, 120-skillStart)
		s.After(over, id, life)
		if st.n == 0 {
			s.StatusAdd(totems, life)
		}
		if st.n == 3 {
			popOldest()
			if rev && asc >= 1 {
				if c.StatusIsActive(field) {
					s.QueueAttack(&aiA1Stellar, 64, 64)
				} else {
					s.QueueAttack(&aiA1, 64, 64)
				}
			}
		}
		st.k[st.n] = totem{id, s.F}
		st.n++
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.After(place, 0, skillStart)
		c.SetCDWithDelay(action.ActionSkill, 4*60, 16)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	var bursts [2]flat.Info
	for i, name := range []string{"Great Secret Art: Tenko Kenshin", "Tenko Thunderbolt"} {
		bursts[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       name,
			AttackTag:  attacks.AttackTagElementalBurst,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       burst[i][c.TalentBurst()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 7)),
		}
	}
	c1Energy := flat.Fn(func(int) { c.AddEnergy(8) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&bursts[0], burstHitmark, burstHitmark)
		for i := range st.n {
			d := burstThunderbolt1Hitmark + i*24
			s.QueueAttack(&bursts[1], d, d)
			if cons >= 1 {
				s.After(c1Energy, 0, d)
			}
			if asc >= 1 {
				c.ResetCD(action.ActionSkill)
			}
		}
		for !rev && st.n > 0 {
			popOldest()
		}
		c.ConsumeEnergy(2)
		c.SetCD(action.ActionBurst, 22*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			c.AddAttackMod(s.Key("yaemiko-a4"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt {
					h.Stats[attributes.DmgP] += c.Stat(attributes.EM) * 0.0015
				}
			})
		}
		if !rev {
			return
		}
		s.OnReact(func(*flat.Hit) { c.AddStatus(reveal, 8*60, true) }, flat.Superconduct, flat.StellarConduct)
		if cons >= 1 {
			electro := flat.StatMod{Key: s.Key(c1Key + "-electro"), Dur: 10 * 60, Hitlag: true, Stat: attributes.ElectroP, Val: 0.5}
			ssc := s.Key(c1Key + "-ssc")
			bonus := func(ai *flat.Info) float64 {
				if ai.AttackTag == attacks.AttackTagDirectStellarConduct {
					return 0.5
				}
				return 0
			}
			give := func(h *flat.Hit) {
				if h.ActorIndex != c.Index {
					return
				}
				for _, x := range s.Chars {
					x.AddStatMod(electro)
					x.AddReactBonusMod(ssc, 10*60, true, bonus)
				}
			}
			s.OnReact(give, flat.Superconduct, flat.StellarConduct)
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarConduct {
					give(h)
				}
			})
		}
		if cons >= 2 {
			for i, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: s.Key(c2Key), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					if i != c.Index && s.Active() != i {
						return 0
					}
					return c2BuffVal[level()]
				}})
			}
		}
		if cons >= 4 {
			c.AddAttackMod(s.Key(c4Key), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += 1
				}
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key(c6Key), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarConduct {
					h.Stats[attributes.CD] += 2
				}
			})
		}
	}
}
