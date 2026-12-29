package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
)

var skillFrames []int

const (
	skillHitmark   = 27
	skillCD        = 10 * 60
	shieldDur      = 18 * 60
	particleICDKey = "valeriy-particle-icd"
)

func init() {
	skillFrames = frames.InitAbilSlice(33)
	skillFrames[action.ActionBurst] = 32
	skillFrames[action.ActionDash] = 32
	skillFrames[action.ActionWalk] = 32
	skillFrames[action.ActionSwap] = 31
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	c.c2OnSkill()

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Bastion Charge",
			AttackTag:        attacks.AttackTagElementalArt,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Electro,
			Durability:       25,
			Mult:             skill[c.TalentLvlSkill()],
			HitlagFactor:     0.05,
			HitlagHaltFrames: 0.02 * 60,
		}
		ap := combat.NewBoxHitOnTarget(c.Core.Combat.Player(), info.Point{Y: -1.7}, 4, 5.7)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)

		// the shield comes first: momentum over the limit goes into the new one
		c.addShield()
		c.addMomentum(momentumSkill * c.c1SkillMult() * c.c4Mult())
	}, skillHitmark)

	c.SetCDWithDelay(action.ActionSkill, skillCD, skillHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionSwap],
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
	c.AddStatus(particleICDKey, 0.3*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 3, attributes.Electro, c.ParticleDelay)
}

type valeriyShield struct {
	*shield.Tmpl
	// excess momentum turned into HP by C2
	excess float64
}

func (c *char) addShield() {
	c.skillShield = &valeriyShield{Tmpl: &shield.Tmpl{
		ActorIndex: c.Index(),
		Target:     -1,
		Name:       "Supercharged Shield",
		Src:        c.Core.F,
		ShieldType: shield.ValeriySkill,
		Ele:        attributes.Electro,
		HP:         c.TotalAtk()*skillShieldAtk[c.TalentLvlSkill()] + skillShieldFlat[c.TalentLvlSkill()],
		Expires:    c.Core.F + shieldDur,
	}}
	c.Core.Player.Shields.Add(c.skillShield)
}
