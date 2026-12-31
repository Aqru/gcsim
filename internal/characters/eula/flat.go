package eula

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

func init() { flat.RegisterChar(keys.Eula, newFlat, "f23275215bf478ad") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 22
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ stacks, grimheart int }{})
	var (
		burstK   = s.PublicStatus(burstKey)
		stackICD = s.Key(burstStackICDKey)
		pressICD = s.Key(pressParticleICDKey)
		holdICD  = s.Key(holdParticleICDKey)
		grimICD  = s.Key(grimheartICD)
		grimK    = s.Key(grimheartDuration)
		cryoK    = s.Key("eula-icewhirl-shred-cryo")
		physK    = s.Key("eula-icewhirl-shred-phys")
		c1K      = s.Key("eula-c1")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("eula %v[%v]", a, k)
			}
		}
	}
	charge := func(h *flat.Hit) {
		if s.Active() != c.Index || s.StatusDuration(burstK) == 0 || h.Dmg == 0 || c.StatusIsActive(stackICD) {
			return
		}
		c.AddStatus(stackICD, 0.1*60, false)
		st.stacks++
		if cons == 6 && s.Rand.Float64() < 0.5 {
			st.stacks++
		}
	}
	grimheart := func() {
		if !c.StatusIsActive(grimK) {
			st.grimheart = 0
		}
		st.grimheart = min(st.grimheart+1, 2)
		c.AddStatus(grimK, 1080, true)
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off := info.Point{Y: attackOffsets[n]}
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, attackHitboxes[n][0], attackFanAngles[n])
		if n == 4 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
		}
		at := s.Pattern(ap)
		for i, mult := range auto[n] {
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
				At:                 at,
			})
		}
	}
	swing := flat.Fn(func(x int) { s.QueueAttack(&normals[x/4][x%4], 0, 0, charge) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i := range normals[n] {
			c.QueueTask(swing, n*4+i, attackHitmarks[n][i])
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}
	// the plunge under the burst of Xianyun
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// skill
	particle := func(icd flat.Key, dur int, num float64) flat.CB {
		return func(*flat.Hit) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, dur, true)
			n := num
			if s.Rand.Float64() < 0.5 {
				n++
			}
			s.QueueParticle(n, attributes.Cryo, c.ParticleDelay)
		}
	}
	pressParticle, holdParticle := particle(pressICD, 0.3*60, 1), particle(holdICD, 0.5*60, 2)
	aiPress := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Icetide Vortex",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           120,
		Element:            attributes.Cryo,
		Durability:         25,
		Mult:               skillPress[c.TalentSkill()],
		HitlagHaltFrames:   0.09 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3.5)),
	}
	aiHold := aiPress
	aiHold.Abil = "Icetide Vortex (Hold)"
	aiHold.PoiseDMG = 150
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.HitlagHaltFrames = 0.12 * 60
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 5.5))
	aiWhirl := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Icetide Vortex (Icewhirl)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       icewhirl[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	aiA1 := flat.Info{
		ActorIndex: c.Index,
		Abil:       a1Abil,
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   180,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       burstExplodeBase[c.TalentBurst()] * 0.5,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 6.5)),
	}
	onPress := func(*flat.Hit) {
		if !c.StatusIsActive(grimICD) {
			c.AddStatus(grimICD, 18, true)
			grimheart()
		}
	}
	var shred [3]flat.CB // by the stacks spent
	for v := 1; v <= 2; v++ {
		shred[v] = func(*flat.Hit) {
			s.AddResistMod(cryoK, 7*v*60, attributes.Cryo, -resRed[c.TalentSkill()])
			s.AddResistMod(physK, 7*v*60, attributes.Physical, -resRed[c.TalentSkill()])
		}
	}
	whirl := flat.Fn(func(v int) { s.QueueAttack(&aiWhirl, 0, 0, shred[v], charge) })
	a1 := flat.Fn(func(int) {
		d := a1Hitmark - (skillHoldHitmark + 1)
		s.QueueAttack(&aiA1, d, d, charge)
	})
	holdCD := 10 * 60
	if cons >= 2 {
		holdCD = 4 * 60
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] == 0 {
			s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark, onPress, pressParticle, charge)
			c.SetCDWithDelay(action.ActionSkill, 60*4, 16)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionDash], action.SkillState)
		}
		s.QueueAttack(&aiHold, skillHoldHitmark, skillHoldHitmark, holdParticle, charge)
		v := 0
		if c.StatusIsActive(grimK) {
			v = st.grimheart
		}
		if v > 0 {
			s.QueueAttack(&aiWhirl, icewhirlHitmarks[0], icewhirlHitmarks[0], shred[v], charge)
		}
		if v == 2 {
			c.QueueTask(whirl, v, icewhirlHitmarks[1])
			if asc >= 1 {
				c.QueueTask(a1, 0, skillHoldHitmark+1)
			}
		}
		if cons >= 1 && v > 0 {
			c.AddStatMod(flat.StatMod{Key: c1K, Dur: (6*v + 6) * 60, Hitlag: true, Stat: attributes.PhyP, Val: 0.3})
		}
		st.grimheart = 0
		c.DeleteStatus(grimK)
		c.SetCDWithDelay(action.ActionSkill, holdCD, 46)
		return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       burstInitialAbil,
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       burstInitial[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 8)),
	}
	aiSword := aiBurst
	aiSword.Abil = burstLightfallAbil
	aiSword.PoiseDMG = 400
	aiSword.Element = attributes.Physical
	aiSword.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5))
	explode := func() {
		if s.StatusDuration(burstK) <= 0 {
			return
		}
		ai := aiSword
		ai.Mult = burstExplodeBase[c.TalentBurst()] + burstExplodeStack[c.TalentBurst()]*float64(min(st.stacks, 30))
		s.QueueAttack(&ai, lightfallHitmark, lightfallHitmark)
		s.StatusDelete(burstK)
		st.stacks = 0
	}
	start := flat.Fn(func(int) { s.StatusAdd(burstK, 600-lightfallHitmark-burstFrames[action.ActionWalk]+1) })
	timeOut := flat.Fn(func(int) { explode() })
	c.Burst = func(flat.Params) flat.Anim {
		st.stacks = 0
		if cons >= 6 {
			st.stacks = 5
		}
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		if asc >= 4 {
			grimheart()
			c.ResetCD(action.ActionSkill)
		}
		s.After(start, 0, burstFrames[action.ActionWalk])
		s.After(timeOut, 0, 600-lightfallHitmark)
		c.ConsumeEnergy(107)
		c.SetCDWithDelay(action.ActionBurst, 20*60, 97)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionWalk], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) { explode() })
		if cons >= 4 && s.ToDeath() {
			c.AddAttackMod(s.Key("eula-c4"), -1, false, func(h *flat.Hit) {
				if (h.Abil == burstLightfallAbil || h.Abil == a1Abil) && s.EnemyHPRatio() < 0.5 {
					h.Stats[attributes.DmgP] += 0.25
				}
			})
		}
	}
}
