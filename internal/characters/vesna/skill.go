package vesna

import (
	"fmt"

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
	swordFrames [][]int

	// the sword itself, only Lv. 1 and 2 have one
	swordHitmarks  = []int{9, 17}
	blade3Hitmarks = []int{24, 24 + 9, 24 + 9 + 8, 24 + 9 + 8 + 9}
)

const (
	skillHitmark   = 29
	skillDur       = 15 * 60
	particleICDKey = "vesna-particle-icd"
	skillKey       = "vesna-skill"

	swordMaxLvl        = 3
	swordMaxLvlUses    = 3
	blade2Delay        = 30 // from the summon to the hit
	blade3FinalHitmark = 24 + 9 + 8 + 9 + 20

	pinionTravel = 17

	essencePerStack = 6 // wind pinions
	maxSwordEssence = 3 * essencePerStack
)

func init() {
	skillFrames = frames.InitAbilSlice(32)
	skillFrames[action.ActionAttack] = 26
	skillFrames[action.ActionSkill] = 27
	skillFrames[action.ActionBurst] = 29
	skillFrames[action.ActionDash] = 28
	skillFrames[action.ActionJump] = 27
	skillFrames[action.ActionWalk] = 32
	skillFrames[action.ActionSwap] = 26

	swordFrames = make([][]int, swordMaxLvl)
	swordFrames[0] = frames.InitAbilSlice(27)
	swordFrames[0][action.ActionAttack] = 27
	swordFrames[0][action.ActionSkill] = 25
	swordFrames[0][action.ActionBurst] = 25
	swordFrames[0][action.ActionDash] = 25
	swordFrames[0][action.ActionJump] = 24
	swordFrames[0][action.ActionWalk] = 24
	swordFrames[0][action.ActionSwap] = swordHitmarks[0]

	swordFrames[1] = frames.InitAbilSlice(49)
	swordFrames[1][action.ActionAttack] = 49
	swordFrames[1][action.ActionSkill] = 39
	swordFrames[1][action.ActionBurst] = 40
	swordFrames[1][action.ActionDash] = 40
	swordFrames[1][action.ActionJump] = 42
	swordFrames[1][action.ActionWalk] = 41
	swordFrames[1][action.ActionSwap] = swordHitmarks[1]

	swordFrames[2] = frames.InitAbilSlice(76)
	swordFrames[2][action.ActionAttack] = 70
	swordFrames[2][action.ActionSkill] = 69
	swordFrames[2][action.ActionBurst] = blade3FinalHitmark
	swordFrames[2][action.ActionDash] = blade3FinalHitmark
	swordFrames[2][action.ActionJump] = blade3FinalHitmark
	swordFrames[2][action.ActionWalk] = blade3FinalHitmark
	swordFrames[2][action.ActionSwap] = blade3FinalHitmark
}

// exitInit ends the mode and clears Disciplinary Action when she leaves the field
func (c *char) exitInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		if args[0].(int) != c.Index() {
			return
		}
		c.exitMode()
		c.a1Clear()
		c.DeleteStatus(c6Key)
	}, "vesna-exit")
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(c6Key) {
		return c.transpose()
	}

	if c.StatusIsActive(skillKey) {
		return c.windborneSword()
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "The Art of Victory",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), skillHitmark, skillHitmark, c.particleCB)

	c.SetCDWithDelay(action.ActionSkill, 18*60, skillHitmark)

	c.enterMode()

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) enterMode() {
	c.AddStatus(skillKey, skillDur+skillHitmark, true)
	c.maxLvlUses = 0
	c.swordLvl = 1

	c.modeSrc = c.Core.F
	src := c.modeSrc
	c.QueueCharTask(func() {
		if c.modeSrc == src {
			c.exitMode()
		}
	}, skillDur+skillHitmark)

	// a stack from a burst used before the mode is still there
	c.addSwordEssence(2 * essencePerStack)

	c.a1Clear()
	c.c2OnSkill()
}

func (c *char) exitMode() {
	if c.modeSrc < 0 {
		return
	}
	c.modeSrc = -1
	c.DeleteStatus(skillKey)
	c.swordEssence = 0
}

func (c *char) canUseSword() bool {
	if c.maxLvlUses >= swordMaxLvlUses+c.c1ExtraUses() {
		return false
	}
	return c.c1FreeSword() || c.swordEssence >= essencePerStack
}

func (c *char) windborneSword() (action.Info, error) {
	lvl := c.swordLvl

	if !c.c1FreeSword() {
		c.swordEssence -= essencePerStack
	}
	// counts for the blades of this sword too
	c.a1AddStack()

	if lvl < swordMaxLvl {
		c.swordLvl++

		hitmark := swordHitmarks[lvl-1]
		ai := c.swordAttack(fmt.Sprintf("Windborne Sword Lv. %d", lvl), skillSword[lvl-1][c.TalentLvlSkill()])
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), hitmark, hitmark, c.particleCB)
		if lvl == 2 {
			c.QueueCharTask(func() {
				ai := c.swordAttack("Windborne Sword Lv. 2 Spirit Blade", skillBlade2[c.TalentLvlSkill()])
				c.toStellar(&ai, skillBlade2SSw[c.TalentLvlSkill()])
				c.queueBlade(ai, 5, blade2Delay)
			}, hitmark)
		}
	} else {
		c.maxLvlUses++

		for _, hitmark := range blade3Hitmarks {
			c.QueueCharTask(func() {
				ai := c.swordAttack("Windborne Sword Lv. 3 Spirit Blade", skillBlade3[c.TalentLvlSkill()])
				c.toStellar(&ai, skillBlade3SSw[c.TalentLvlSkill()])
				c.queueBlade(ai, 5, 0)
			}, hitmark)
		}

		c.QueueCharTask(func() {
			ai := c.swordAttack("Windborne Sword Lv. 3 Spirit Blade Final Hit", skillBlade3Final[c.TalentLvlSkill()])
			c.toStellar(&ai, skillBlade3FinalSSw[c.TalentLvlSkill()])
			c.queueBlade(ai, 5, 0)

			// the mode ends with the animation of the last sword, not when it is used
			if c.maxLvlUses >= swordMaxLvlUses+c.c1ExtraUses() {
				c.QueueCharTask(c.exitMode, 1)
			}
		}, blade3FinalHitmark)

		c.c6OnMaxLvlSword()
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(swordFrames[lvl-1]),
		AnimationLength: swordFrames[lvl-1][action.InvalidAction],
		CanQueueAfter:   swordFrames[lvl-1][action.ActionSwap], // earliest cancel
		State:           action.SkillState,
	}, nil
}

// swordAttack is a hit of Windborne Sword, its blades or a pinion: they all share one ICD
func (c *char) swordAttack(abil string, mult float64) info.AttackInfo {
	return info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       abil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupVesnaSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       mult,
	}
}

// queueBlade queues a Spirit Blade. The kind of its DMG is set when it is summoned, stats and
// Disciplinary Action when it hits.
func (c *char) queueBlade(ai info.AttackInfo, radius float64, delay int) {
	hit := func() {
		ai.Mult *= c.a1Mult()
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, radius), 0, 0, c.particleCB)
	}
	if delay == 0 {
		hit()
		return
	}
	c.Core.Tasks.Add(hit, delay)
}

// queuePinions summons count wind pinions after delay, if she is in the mode by then
func (c *char) queuePinions(count, delay int) {
	c.QueueCharTask(func() {
		if !c.StatusIsActive(skillKey) {
			return
		}
		// the essence is for the summon, the pinions may miss
		c.addSwordEssence(count)
		ai := c.swordAttack("Wind Pinion", skillPinion[c.TalentLvlSkill()])
		for range count {
			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 0.6), pinionTravel, pinionTravel, c.particleCB)
		}
	}, delay)
}

func (c *char) particleCB(ac info.AttackCB) {
	if ac.Target.Type() != info.TargettableEnemy {
		return
	}

	if c.StatusIsActive(particleICDKey) {
		return
	}

	c.AddStatus(particleICDKey, 2.5*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 1, attributes.Anemo, c.ParticleDelay)
}

func (c *char) addSwordEssence(pinions int) {
	c.swordEssence = min(c.swordEssence+pinions, maxSwordEssence)
	c.Core.Log.NewEvent("vesna gained sword essence", glog.LogCharacterEvent, c.Index()).Write("pinions", c.swordEssence)
}
