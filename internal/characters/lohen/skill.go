package lohen

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillFrames []int

	// Etched Into Bone and Soul
	raidFrames   []int
	raidHitmarks = []int{28, 28 + 7, 28 + 7 + 10, 28 + 7 + 10 + 7}
	raidRadius   = []float64{2, 2, 2, 2.5}

	joyChargeKeys = []string{"lohen-joy-charge-1-icd", "lohen-joy-charge-2-icd"}
)

const (
	skillHitmark   = 19
	skillDur       = 13 * 60
	particleICDKey = "lohen-particle-icd"
	skillKey       = "lohen-masterstroke"

	joyAttackKey = "lohen-joy-attack-icd"
	joyMax       = 100

	raidStart = 23 // the dash is over, the resources are taken
)

func init() {
	skillFrames = frames.InitAbilSlice(24)
	skillFrames[action.ActionAttack] = 20
	skillFrames[action.ActionSkill] = 22
	skillFrames[action.ActionBurst] = 22
	skillFrames[action.ActionDash] = 24
	skillFrames[action.ActionJump] = 23
	skillFrames[action.ActionWalk] = 22
	skillFrames[action.ActionSwap] = 21

	raidFrames = frames.InitAbilSlice(80)
	raidFrames[action.ActionAttack] = 78
	raidFrames[action.ActionDash] = 79
	raidFrames[action.ActionJump] = 79
	raidFrames[action.ActionSwap] = 79
}

func (c *char) exitInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) != c.Index() {
			return
		}
		c.DeleteStatus(skillKey)
	}, "lohen-exit")
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(skillKey) {
		return c.raid(), nil
	}

	// 0 DMG, but it stacks weapons that count hits
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Unforeseen Strike (0 DMG)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3), skillHitmark, skillHitmark)

	c.joy = 0
	c.will = 0
	c.raidsUsed = 0
	c.c6ExtraRaid = false
	c.AddStatus(skillKey, skillDur+skillHitmark, true)
	c.SetCDWithDelay(action.ActionSkill, 18*60, skillHitmark)

	c.gainHighSpirits()
	c.c4OnMode()

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionAttack], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) maxRaids() int {
	if c.Base.Cons >= 6 {
		return 5
	}
	return 3
}

// raid is the special skill, Etched Into Bone and Soul
func (c *char) raid() action.Info {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Etched Into Bone and Soul",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSpear,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillPierce[c.TalentLvlSkill()],
	}

	c.joy = 0
	c.raidsUsed++

	var will, cd float64
	c.QueueCharTask(func() {
		will = c.useWill()
		cd = c.c6CritDMG()
		ai.Mult *= willMult(will)
		c.c6Extend()
	}, raidStart)

	for i, hitmark := range raidHitmarks {
		c.QueueCharTask(func() {
			snap := c.Snapshot(&ai)
			snap.Stats[attributes.CD] += cd
			ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, raidRadius[i])
			c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.particleCB)

			if i < len(raidHitmarks)-1 {
				return
			}
			c.hexereiBuff(will)
			c.c6Refill()
			c.c2Gain()
		}, hitmark)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(raidFrames),
		AnimationLength: raidFrames[action.InvalidAction],
		CanQueueAfter:   raidFrames[action.ActionAttack], // earliest cancel
		State:           action.SkillState,
	}
}

func (c *char) particleCB(ac info.AttackCB) {
	if ac.Target.Type() != info.TargettableEnemy {
		return
	}

	if c.StatusIsActive(particleICDKey) {
		return
	}

	c.AddStatus(particleICDKey, 2*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Cryo, c.ParticleDelay)
}

// joyCB: Normal Attacks and each of the hits of the Charged Attack have an ICD of their own
func (c *char) joyCB(icdKey string) info.AttackCBFunc {
	return func(ac info.AttackCB) {
		if ac.Target.Type() != info.TargettableEnemy {
			return
		}
		if !c.StatusIsActive(skillKey) || c.raidsUsed >= c.maxRaids() || c.StatusIsActive(icdKey) {
			return
		}

		c.AddStatus(icdKey, 0.1*60, true)
		c.joy = min(c.joy+17, joyMax)
		c.Core.Log.NewEvent("lohen gained joy", glog.LogCharacterEvent, c.Index()).Write("joy", c.joy)
	}
}
