package nefer

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	shadowDanceKey = "nefer-shadow-dance"
	shadowDanceDur = 9 * 60
	maxPhantasms   = 3

	skillHitmark   = 24
	skillCDStart   = 22
	particleICDKey = "nefer-particle-icd"
)

var skillFrames []int

func init() {
	skillFrames = frames.InitAbilSlice(52)
	skillFrames[action.ActionAttack] = 26
	skillFrames[action.ActionCharge] = 29
	skillFrames[action.ActionBurst] = 38
	skillFrames[action.ActionDash] = 38
	skillFrames[action.ActionJump] = 38
	skillFrames[action.ActionWalk] = 34
	skillFrames[action.ActionSwap] = 25
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	// the state, the hit and C2's stacks all come from the same moment of the animation
	c.QueueCharTask(func() {
		c.startShadowDance()
		c.a1OnSkill()
		c.c2OnSkill()
	}, skillCDStart)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:   c.Index(),
			Abil:         "Senet Strategy: Dance of a Thousand Nights",
			AttackTag:    attacks.AttackTagElementalArt,
			ICDTag:       attacks.ICDTagElementalArt,
			ICDGroup:     attacks.ICDGroupDefault,
			StrikeType:   attacks.StrikeTypeDefault,
			Element:      attributes.Dendro,
			Durability:   25,
			HitlagFactor: 0.01,
			Mult:         skillAtk[c.TalentLvlSkill()],
			FlatDmg:      skillEM[c.TalentLvlSkill()] * c.Stat(attributes.EM),
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), 0, 0, c.particleCB)
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, 9*60, skillCDStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap],
		State:           action.SkillState,
	}, nil
}

func (c *char) startShadowDance() {
	c.AddStatus(shadowDanceKey, shadowDanceDur, true)
	c.phantasmCharges = maxPhantasms
	c.danceSrc = c.Core.F
	c.c4Shred(c.danceSrc)
}

// Shadow Dance ends when its time is up, when Nefer leaves the field or after the third Phantasm Performance.
func (c *char) endShadowDance() {
	c.DeleteStatus(shadowDanceKey)
	c.phantasmCharges = 0
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(particleICDKey) {
		return
	}
	c.AddStatus(particleICDKey, 0.2*60, false)

	count := 2.0
	if c.Core.Rand.Float64() < 0.6667 {
		count = 3
	}
	c.Core.QueueParticle(c.Base.Key.String(), count, attributes.Dendro, c.ParticleDelay)
}
