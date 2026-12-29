package kachina

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var chargeFrames []int

const chargeHitmark = 20

func init() {
	chargeFrames = frames.InitAbilSlice(55)
	chargeFrames[action.ActionAttack] = 50
	chargeFrames[action.ActionSkill] = 50
	chargeFrames[action.ActionBurst] = 50
	chargeFrames[action.ActionDash] = 50
	chargeFrames[action.ActionJump] = 50
	chargeFrames[action.ActionSwap] = 49
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex:   c.Index(),
		Abil:         "Charge",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagExtraAttack,
		ICDGroup:     attacks.ICDGroupPoleExtraAttack,
		StrikeType:   attacks.StrikeTypeSpear,
		Element:      attributes.Physical,
		Durability:   25,
		Mult:         charge[c.TalentLvlAttack()],
		HitlagFactor: 0.01,
		IsDeployable: true,
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3.5),
		chargeHitmark,
		chargeHitmark,
	)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeFrames[action.ActionSwap],
		State:           action.ChargeAttackState,
	}, nil
}
