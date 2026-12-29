package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const (
	burstEssenceFrame = 98
	burstHitmark      = 132
)

func init() {
	burstFrames = frames.InitAbilSlice(128)
	burstFrames[action.ActionAttack] = 125
	burstFrames[action.ActionSkill] = 125
	burstFrames[action.ActionDash] = 126
	burstFrames[action.ActionWalk] = 112
	burstFrames[action.ActionSwap] = 126
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.SetCD(action.ActionBurst, 15*60)
	c.ConsumeEnergy(7)

	// counts for the blade of this burst too
	c.a1AddStack()

	c.QueueCharTask(func() {
		// kept until the next mode if she is not in one
		c.addSwordEssence(essencePerStack)

		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "For the Tsaritsa! Spirit Blade",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       burst[c.TalentLvlBurst()],
		}
		c.toStellar(&ai, burstSSw[c.TalentLvlBurst()])
		c.queueBlade(ai, 6.5, burstHitmark-burstEssenceFrame)
	}, burstEssenceFrame)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionWalk], // earliest cancel
		State:           action.BurstState,
	}, nil
}
