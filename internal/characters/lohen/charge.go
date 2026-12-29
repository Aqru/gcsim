package lohen

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var chargeFrames []int

var chargeHitmarks = []int{18, 18 + 8}

func init() {
	chargeFrames = frames.InitAbilSlice(40)
	chargeFrames[action.ActionAttack] = 32
	chargeFrames[action.ActionSkill] = 27
	chargeFrames[action.ActionBurst] = 27
	chargeFrames[action.ActionDash] = chargeHitmarks[1]
	chargeFrames[action.ActionJump] = chargeHitmarks[1]
	chargeFrames[action.ActionWalk] = 39
	chargeFrames[action.ActionSwap] = 30
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	mode := c.StatusIsActive(skillKey)
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentLvlAttack()],
		CanBeDefenseHalted: true,
	}
	if mode {
		ai.Abil += " (Masterstroke)"
		ai.Element = attributes.Cryo
		ai.IgnoreInfusion = true
		ai.Mult = skillCharge[c.TalentLvlSkill()]
	}

	ap := combat.NewBoxHit(
		c.Core.Combat.Player(),
		c.Core.Combat.PrimaryTarget(),
		info.Point{Y: 1.5},
		3.3,
		3,
	)
	for i, hitmark := range chargeHitmarks {
		var cbs []info.AttackCBFunc
		if mode {
			cbs = []info.AttackCBFunc{c.particleCB, c.joyCB(joyChargeKeys[i]), c.c2CB}
		}
		c.Core.QueueAttack(ai, ap, hitmark, hitmark, cbs...)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeHitmarks[1],
		State:           action.ChargeAttackState,
	}, nil
}
