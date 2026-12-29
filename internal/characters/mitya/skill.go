package mitya

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillFrames       []int
	skillHoldFrames   []int
	skillRecastFrames []int
)

const (
	skillHitmark     = 23
	skillCDStart     = 22
	skillHoldHitmark = 36
	skillHoldCDStart = 35
	skillDur         = 25 * 60
	skillInterval    = 1.5 * 60
	skillRecastDur   = 6 * 60
	detonateDelay    = 0.25 * 60
	coreKey          = "mitya-core"
	particleICDKey   = "mitya-particle-icd"
	skillRecastKey   = "mitya-skill-recast"
	skillRecastCDKey = "mitya-skill-recast-cd"
)

func init() {
	skillFrames = frames.InitAbilSlice(29)
	skillFrames[action.ActionAttack] = 27
	skillFrames[action.ActionCharge] = 24
	skillFrames[action.ActionSkill] = 25
	skillFrames[action.ActionBurst] = 25
	skillFrames[action.ActionDash] = 29
	skillFrames[action.ActionJump] = 27
	skillFrames[action.ActionWalk] = 28
	skillFrames[action.ActionSwap] = 23

	skillHoldFrames = frames.InitAbilSlice(57)
	skillHoldFrames[action.ActionAttack] = 55
	skillHoldFrames[action.ActionCharge] = 55 // TODO: add the normal CA somewhere
	skillHoldFrames[action.ActionSkill] = 55
	skillHoldFrames[action.ActionBurst] = 55
	skillHoldFrames[action.ActionDash] = 44
	skillHoldFrames[action.ActionJump] = 44
	skillHoldFrames[action.ActionSwap] = 43

	skillRecastFrames = frames.InitAbilSlice(1)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if p["recast"] != 0 {
		return c.skillRecast()
	}

	if p["hold"] != 0 {
		return c.skillHold(), nil
	}
	return c.skillPress(), nil
}

func (c *char) skillPress() action.Info {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Skill (Press)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       skillPress[c.TalentLvlSkill()],
		}

		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5.5),
			skillHitmark-skillCDStart,
			skillHitmark-skillCDStart,
			c.particleCB,
		)
		c.newCore(coreSteady)
	}, skillCDStart)

	c.SetCDWithDelay(action.ActionSkill, 18*60, skillCDStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}
}

func (c *char) skillHold() action.Info {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Skill (Hold)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       skillHold[c.TalentLvlSkill()],
		}

		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5.5),
			skillHoldHitmark-skillHoldCDStart,
			skillHoldHitmark-skillHoldCDStart,
			c.particleCB,
		)
		c.newCore(coreOverloaded)
	}, skillHoldCDStart)

	c.SetCDWithDelay(action.ActionSkill, 18*60, skillHoldCDStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillHoldFrames),
		AnimationLength: skillHoldFrames[action.InvalidAction],
		CanQueueAfter:   skillHoldFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}
}

func (c *char) skillRecast() (action.Info, error) {
	if !c.StatusIsActive(skillRecastKey) {
		return action.Info{}, fmt.Errorf("cannot recast skill, not in recast period")
	}
	c.AddStatus(skillRecastCDKey, 1.5*60, false)
	// no detonation: switching isn't creating another core
	if c.core == coreSteady {
		c.setCore(coreOverloaded)
	} else {
		c.setCore(coreSteady)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(skillRecastFrames),
		AnimationLength: skillRecastFrames[action.InvalidAction],
		CanQueueAfter:   skillRecastFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 6*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Electro, c.ParticleDelay)
}

type coreState int

const (
	coreNone coreState = iota
	coreSteady
	coreOverloaded
)

func (c *char) newCore(state coreState) {
	c.endCore()
	c.AddStatus(skillRecastKey, skillRecastDur, false)
	c.AddStatus(skillRecastCDKey, 1.5*60, false)
	c.setCoreDur(skillDur)
	c.setCore(state)
	c.c1OnSkill()
}

func (c *char) setCore(state coreState) {
	c.core = state
	c.pulseSrc++
	if state == coreSteady {
		src := c.pulseSrc
		c.Core.Tasks.Add(func() { c.pulse(src) }, skillInterval)
	}
	c.c2Shred()
}

func (c *char) setCoreDur(dur int) {
	c.AddStatus(coreKey, dur, false)
	c.coreSrc++
	src := c.coreSrc
	c.Core.Tasks.Add(func() {
		if c.coreSrc == src {
			c.endCore()
		}
	}, dur)
}

func (c *char) endCore() {
	if c.core == coreSteady {
		c.detonate()
	}
	c.core = coreNone
	c.coreSrc++
	c.pulseSrc++
	c.DeleteStatus(coreKey)
	c.DeleteStatus(skillRecastKey)
}

// coreArea is where the core deals its AoE: it follows a nearby enemy
func (c *char) coreArea() info.AttackPattern {
	return combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 5)
}

// detonate: a Steady State core that ends takes all beacons with it
func (c *char) detonate() {
	n := c.beacons
	if n == 0 {
		return
	}
	c.beacons = 0
	c.Core.Log.NewEvent("mitya detonates beacons", glog.LogCharacterEvent, c.Index()).Write("count", n)
	c.Core.Tasks.Add(func() {
		c.stellarHit("Beacon Detonation", skillPrismShardPerPrism[c.TalentLvlSkill()]*float64(n)*c.c6SteadyMult(), c.coreArea(), 0)
		for range n {
			c.onBeaconConsumed(true)
		}
	}, detonateDelay)
}

func (c *char) pulse(src int) {
	if c.pulseSrc != src {
		return
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Skill Pulse",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillPulse[c.TalentLvlSkill()] * c.c6SteadyMult(),
	}
	c.Core.QueueAttack(ai, c.coreArea(), 0, 0)

	c.Core.Tasks.Add(func() { c.pulse(src) }, skillInterval)
}
