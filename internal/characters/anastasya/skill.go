package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillFrames     []int
	skillHoldFrames []int
)

const (
	skillTapKey         = "anastasya-skill-tap"
	skillHoldKey        = "anastasya-skill-hold"
	skillTapHitmark     = 17
	skillHoldHitmark    = 10
	skillTapDur         = 20 * 60
	skillHoldDur        = 15 * 60
	skillRadius         = 5
	skillFirstTickDelay = 139 - skillTapHitmark
	crownInterval       = 118
	crownRadius         = 6
	crownSecondHit      = 6
	crownThirdHit       = 12
	skillParticleICDKey = "anastasya-particle-icd"
)

func init() {
	skillFrames = frames.InitAbilSlice(35)
	skillHoldFrames = frames.InitAbilSlice(55)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.triumphReady {
		return c.skillTriumph()
	}

	if unseal := p["unseal"]; unseal > 0 {
		return c.skillDoom(unseal)
	}

	if c.c6HonorIsReady() {
		return c.c6Skill(), nil
	}

	if p["hold"] > 0 {
		return c.skillHold(p)
	}
	return c.skillTap(p)
}

func (c *char) skillTap(_ map[string]int) (action.Info, error) {
	src := c.Core.F
	c.skillSrc = src
	if c.getBlessing() == honor {
		c.endHonor()
	}

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Polestar's Divine Judgment (Tap)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       skillTap[c.TalentLvlSkill()],
		}

		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, skillRadius)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)

		c.QueueCharTask(func() { c.skillTicker(src) }, skillFirstTickDelay)
	}, skillTapHitmark)

	// while the love burst holds the crown's timer, a new crown doesn't run out either
	c.AddStatus(skillTapKey, skillTapDur+max(c.StatusDuration(burstLoveFreezeKey), 0), true)

	c.SetCDWithDelay(action.ActionSkill, 15*60, 14)

	c.a1OnSkill()
	c.c2OnSkillLove()
	c.c6OnSkill(love)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) skillTicker(src int) {
	if c.skillSrc != src {
		return
	}

	if !c.StatusIsActive(skillTapKey) {
		return
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Palestar Crown",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupAnastasyaSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillCrown[c.TalentLvlSkill()],
	}

	c.Core.QueueAttack(ai, c.crownArea(), 0, 0)

	c.Core.Tasks.Add(func() {
		c.toStellar(&ai, skillCrownSSC[c.TalentLvlSkill()], skillCrownSSw[c.TalentLvlSkill()])
		c.Core.QueueAttack(ai, c.crownArea(), 0, 0)
		if c.seal.active && c.seal.blessing == love {
			c.Core.Tasks.Add(c.burstLoveCrownHit, crownThirdHit)
		}
	}, crownSecondHit)

	c.QueueCharTask(func() { c.skillTicker(src) }, crownInterval)
}

func (c *char) crownArea() info.AttackPattern {
	return combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, crownRadius)
}

func (c *char) skillHold(_ map[string]int) (action.Info, error) {
	c.skillSrc = c.Core.F // stops the crown

	c.QueueCharTask(func() {
		c.endLove()
		c.a1OnSkill()
		c.AddStatus(skillHoldKey, skillHoldDur, true)
		c.SetCD(action.ActionSkill, 15*60)
		c.c2OnSkillHonor()
		c.c6OnSkill(honor)
	}, 15)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Polestar's Divine Judgment (Hold)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       skillHold[c.TalentLvlSkill()],
		}

		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, skillRadius)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
	}, skillHoldHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillHoldFrames),
		AnimationLength: skillHoldFrames[action.InvalidAction],
		CanQueueAfter:   skillHoldFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(skillParticleICDKey) {
		return
	}
	c.AddStatus(skillParticleICDKey, 15*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Cryo, c.ParticleDelay)
}

type blessingState int

const (
	love blessingState = iota
	honor
)

func (c *char) getBlessing() blessingState {
	if c.StatusIsActive(skillHoldKey) {
		return honor
	}

	return love
}
