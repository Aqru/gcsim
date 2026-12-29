package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

var (
	skillFrames        []int
	skillSpecialFrames []int
)

const (
	skillHitmark = 22
	// both special skills share one animation; the hit comes at 53.6% of it
	skillSpecialHitmark = 42

	anchorKey      = "danica-skill"
	anchorDur      = 25 * 60
	coordICDKey    = "danica-skill-icd"
	coordICD       = 1.5 * 60
	coordDelay     = 5
	willICDKey     = "danica-will-icd"
	willICD        = 0.1 * 60
	particleICDKey = "danica-particle-icd"
	particleICD    = 16 * 60
	guardCDKey     = "danica-protect-cd"
	guardCD        = 16 * 60

	willMax       = 100
	willOffField  = 50
	willAnchorHit = 25
	purgeMax      = 5
	// each Will to Purge lets the next Normal Attack string start one hit later
	normalSkipMax = 3
)

func init() {
	skillFrames = frames.InitAbilSlice(44)
	skillFrames[action.ActionBurst] = 34
	skillFrames[action.ActionDash] = 34
	skillFrames[action.ActionJump] = 34

	skillSpecialFrames = frames.InitAbilSlice(60)
}

func (c *char) anchorActive() bool { return c.StatusIsActive(anchorKey) }

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.entering {
		return c.protect(), nil
	}
	if c.purgeReady() {
		return c.purge(false), nil
	}

	c.QueueCharTask(func() {
		// recasting deals DMG but does not touch an anchor that is still there
		if !c.anchorActive() {
			c.will = 0
			c.DeleteStatus(guardCDKey)
			c.startAnchor()
		}
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               "Scouring Anchor",
			AttackTag:          attacks.AttackTagElementalArt,
			ICDTag:             attacks.ICDTagNone,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeDefault,
			PoiseDMG:           50,
			Element:            attributes.Electro,
			Durability:         25,
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.04 * 60,
			Mult:               skill[c.TalentLvlSkill()],
			CanBeDefenseHalted: true,
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 4.5)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, 18*60, 20)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

// startAnchor summons the Storm Anchor or resets its duration
func (c *char) startAnchor() {
	fresh := !c.anchorActive()
	c.anchorSrc = c.Core.F
	src := c.anchorSrc
	c.AddStatus(anchorKey, anchorDur, true)
	c.QueueCharTask(func() {
		if c.anchorSrc == src {
			c.endAnchor()
		}
	}, anchorDur)
	if fresh {
		c.a1Tick(src)
	} else {
		// keep the RES shred going under the new src
		c.QueueCharTask(func() { c.a1Tick(src) }, a1Interval)
	}
	c.c2ResetChorus()
}

func (c *char) endAnchor() {
	c.anchorSrc = -1
	c.DeleteStatus(anchorKey)
	c.will = 0
	c.setForm(formNone)
	c.c2ClearChorus()
}

func (c *char) setForm(f formState) {
	if f == c.form {
		return
	}
	// what a form gives ends with it, the burst's enhancements included
	if c.form != formNone {
		c.DeleteStatus(burstKey)
		c.formalAtk = 0
	}
	c.form = f
	c.purges = 0
	c.nextNormal = 0
	c.a4Stacks = 0
	c.removeShield()
}

// protect is the special skill Will to Protect, used on swapping in
func (c *char) protect() action.Info {
	c.entering = false
	c.will = 0
	c.setForm(formGuard)
	c.guardSrc = c.Core.F
	src := c.guardSrc
	c.QueueCharTask(func() {
		if c.form == formGuard && c.guardSrc == src {
			c.setForm(formNone)
		}
	}, anchorDur)
	c.AddStatus(guardCDKey, guardCD, false)
	c.startAnchor()
	c.newShield()
	c.c1OnSpecial()

	c.QueueCharTask(func() {
		ai := c.specialAttack("Will to Protect", skillProtect[c.TalentLvlSkill()])
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
	}, skillSpecialHitmark)

	return c.specialInfo()
}

func (c *char) purgeReady() bool {
	return c.Core.Player.Active() == c.Index() && c.anchorActive() && c.form != formGuard && c.will >= willMax
}

// purge is the special skill Will to Purge, used on field. edict: C2's held Normal Attack
func (c *char) purge(edict bool) action.Info {
	c.will = 0
	c.setForm(formCleaner)
	if edict {
		c.c2ResetChorus()
	}
	if c.Base.Ascension >= 4 {
		c.a4Stacks = min(c.a4Stacks+1, 3)
	}
	c.nextNormal = min(c.nextNormal+1, normalSkipMax)
	c.c1OnSpecial()
	c.c4OnPurge()

	mult := skillPurge[c.TalentLvlSkill()]
	if c.formalActive() {
		mult *= 1 + burstPurge[c.TalentLvlBurst()]*c.c1FormalMult(formCleaner)
	}
	if edict {
		mult *= 1.5
	}

	c.QueueCharTask(func() {
		ai := c.specialAttack("Will to Purge", mult)
		snap := c.Snapshot(&ai)
		c.c6Purge(&snap)
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6)
		c.Core.QueueAttackWithSnap(ai, snap, ap, 0)
		c.purges++
		if c.purges >= purgeMax {
			// after the hit, so that it still has everything the anchor gives
			src := c.anchorSrc
			c.QueueCharTask(func() {
				if c.anchorSrc == src {
					c.endAnchor()
				}
			}, 1)
		}
	}, skillSpecialHitmark)

	return c.specialInfo()
}

func (c *char) specialAttack(abil string, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             abil + stellarConductText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         100,
		Element:          attributes.Electro,
		Mult:             mult,
		IgnoreDefPercent: 1,
	}
}

func (c *char) specialInfo() action.Info {
	return action.Info{
		Frames:          frames.NewAbilFunc(skillSpecialFrames),
		AnimationLength: skillSpecialFrames[action.InvalidAction],
		CanQueueAfter:   skillSpecialFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}
}

func (c *char) skillInit() {
	c.anchorSrc = -1

	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if !c.anchorActive() || c.Core.Player.Active() == c.Index() {
			return
		}
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if c.Core.Player.Active() != atk.Info.ActorIndex {
			return
		}
		switch atk.Info.Element {
		case attributes.Electro, attributes.Cryo:
		default:
			return
		}

		if c.form != formCleaner && !c.StatusIsActive(willICDKey) {
			c.AddStatus(willICDKey, willICD, true)
			c.addWill(willOffField)
		}

		if c.StatusIsActive(coordICDKey) {
			return
		}
		c.AddStatus(coordICDKey, coordICD, true)
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Storm Anchor (Coordinated)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       skillCoord[c.TalentLvlSkill()],
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(e, nil, 4), coordDelay, coordDelay)
	}, "danica-anchor")

	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev, next := args[0].(int), args[1].(int)
		if prev == c.Index() {
			c.onExit()
		}
		if next != c.Index() || !c.protectReady() {
			return
		}
		c.entering = true
		if err := c.Core.Player.Exec(action.ActionSkill, c.Base.Key, map[string]int{}); err != nil {
			panic(err)
		}
	}, "danica-swap")
}

func (c *char) protectReady() bool {
	if c.c2TakeEntry() {
		return true
	}
	return c.will >= willMax && c.anchorActive() && c.form != formCleaner && !c.StatusIsActive(guardCDKey)
}

func (c *char) onExit() {
	c.DeleteStatus(c2EdictKey)
	if c.form == formCleaner {
		c.removeShield()
	}
}

func (c *char) addWill(amt float64) {
	c.will = min(c.will+amt, willMax)
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, particleICD, false)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Electro, c.ParticleDelay)
}
