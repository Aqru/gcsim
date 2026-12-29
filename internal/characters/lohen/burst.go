package lohen

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	burstFrames []int
	// the hits of its gadget, from its creation
	burstHitmarks = []int{12, 36, 42, 48, 54, 78}
)

const (
	burstGadgetFrame = 89
	burstStateEnd    = 101
)

func init() {
	burstFrames = frames.InitAbilSlice(130) // Q -> W
	burstFrames[action.ActionAttack] = 129  // Q -> N1
	burstFrames[action.ActionSkill] = 129   // Q -> E
	burstFrames[action.ActionSwap] = 129    // Q -> Swap
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(skillKey) {
		c.ExtendStatus(skillKey, 1.65*60)
	}

	c.QueueCharTask(c.burstGadget, burstGadgetFrame)
	c.QueueCharTask(func() {
		c.c6Refill()
		c.c2Gain()
	}, burstStateEnd)

	c.ConsumeEnergy(7)
	c.SetCD(action.ActionBurst, 15*60)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstGadget() {
	c.c4OnBurst()
	will := c.useWill()
	c.hexereiBuff(will)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Manifest Judgment",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()] * willMult(will),
	}
	snap := c.Snapshot(&ai)
	snap.Stats[attributes.CD] += c.c6CritDMG()

	for i, delay := range burstHitmarks {
		radius := 5.0
		if i == len(burstHitmarks)-1 {
			radius = 6.5
		}
		c.Core.QueueAttackWithSnap(ai, snap, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, radius), delay)
	}
}
