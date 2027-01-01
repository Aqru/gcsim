package keqing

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

func init() { flat.RegisterChar(keys.Keqing, newFlat, "4d2a26d64059a920") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 8
	cons, asc := c.Cons, c.Base.Ascension
	var (
		stiletto = s.PublicStatus(stilettoKey)
		partICD  = s.Key(particleICDKey)
		c2ICD    = s.Key(c2ICDKey)
		infused  = s.Key("keqinginfuse")
		a1       = s.Key("keqing-a1")
		c4       = s.Key("keqing-c4")
		c6       = [...]flat.Key{s.Key("keqing-c6-attack"), s.Key("keqing-c6-charge"), s.Key("keqing-c6-skill"), s.Key("keqing-c6-burst")}
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("keqing %v with parameters", a)
		}
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge {
			return 25
		}
		return -1
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && s.StatusDuration(stiletto) > 0 }
	onC6 := func(i int) {
		if cons >= 6 {
			c.AddStatMod(flat.StatMod{Key: c6[i], Dur: 480, Hitlag: true, Stat: attributes.ElectroP, Val: 0.06})
		}
	}
	var onC2 flat.CB
	if cons >= 2 {
		onC2 = func(*flat.Hit) {
			if s.Active() != c.Index || !s.AuraContains(attributes.Electro) || c.StatusIsActive(c2ICD) {
				return
			}
			if s.Rand.Float64() < 0.5 {
				c.AddStatus(c2ICD, 5*60, true)
				s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
			}
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.6*60, true)
		count := 2.0
		if s.Rand.Float64() < 0.5 {
			count = 3
		}
		s.QueueParticle(count, attributes.Electro, c.ParticleDelay)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		center := s.Player()
		if n == 4 {
			center = s.Target()
		}
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHit(s.Player(), center, off, box[0])
		if n == 0 {
			ap = combat.NewBoxHit(s.Player(), center, off, box[0], box[1])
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
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0, onC2) })
	toCharge := func(next action.Action) bool { return next == action.ActionCharge }
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i, m := range attackHitmarks[n] {
			c.QueueTask(hit, n<<4|i, m)
		}
		onC6(0)
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		if n == 0 {
			a.Normalized = toCharge
		}
		c.AdvanceNormal()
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
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: chargeOffsets[i]}, chargeRadius[i])),
		})
	}
	aiClap := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Thunderclap Slash",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Electro,
		Durability: 50,
		Mult:       skillCA[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i], onC2)
		}
		if s.StatusDuration(stiletto) > 0 {
			s.StatusDelete(stiletto)
			for i := range 2 {
				s.QueueAttack(&aiClap, chargeHitmarks[i], chargeHitmarks[i], particle)
			}
		}
		onC6(1)
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	aiFirst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Stellar Restoration",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1.6)),
	}
	aiFrom := aiFirst
	aiFrom.Abil = "Stellar Restoration (C1)"
	aiFrom.AttackTag = attacks.AttackTagElementalArtHold
	aiFrom.ICDTag = attacks.ICDTagElementalArt
	aiFrom.Mult = .5
	aiFrom.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2))
	aiTo := aiFrom
	aiTo.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 1.5}, 2))
	aiSlash := aiClap
	aiSlash.Abil = "Stellar Restoration (Slashing)"
	aiSlash.Mult = skillPress[c.TalentSkill()]
	aiSlash.HitlagHaltFrames = 0.09 * 60
	aiSlash.HitlagFactor = 0.01
	aiSlash.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3))
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	c.Skill = func(flat.Params) flat.Anim {
		if s.StatusDuration(stiletto) == 0 {
			s.QueueAttack(&aiFirst, skillHitmark, skillHitmark)
			onC6(2)
			s.StatusAdd(stiletto, 5*60+20)
			c.SetCDWithDelay(action.ActionSkill, 7*60+30, 20)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
		}
		if cons >= 1 {
			s.QueueAttack(&aiFrom, 3, 3)
			s.QueueAttack(&aiTo, skillRecastHitmark, skillRecastHitmark)
		}
		s.QueueAttack(&aiSlash, skillRecastHitmark, skillRecastHitmark, particle)
		if asc >= 1 {
			c.AddStatus(infused, 5*60+20, true)
			c.AddInfusion(a1, attributes.Electro, 5*60+20, true, tags)
		}
		s.StatusDelete(stiletto)
		return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionDash], action.SkillState)
	}

	// burst
	a4 := s.StatMods("keqing-a4", 480, true, []attributes.Stat{attributes.CR, attributes.ER}, func(int) float64 { return 0.15 })
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Starward Sword (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstInitial[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 8)),
	}
	aiDot, aiLast := aiBurst, aiBurst
	aiDot.Abil = "Starward Sword (Consecutive Slash)"
	aiDot.Mult = burstDot[c.TalentBurst()]
	aiLast.Abil = "Starward Sword (Last Attack)"
	aiLast.Mult = burstFinal[c.TalentBurst()]
	c.Burst = func(flat.Params) flat.Anim {
		if asc >= 4 {
			a4(c)
		}
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		for i := 82; i < 162; i += 11 {
			s.QueueAttack(&aiDot, i, i)
		}
		s.QueueAttack(&aiLast, 197, 197)
		onC6(3)
		c.ConsumeEnergy(55)
		c.SetCDWithDelay(action.ActionBurst, 720, 52)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 4 {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == c.Index {
					c.AddStatMod(flat.StatMod{Key: c4, Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.25})
				}
			}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.SwirlElectro, flat.CrystallizeElectro, flat.Quicken, flat.Aggravate, flat.Hyperbloom)
		}
	}
}
