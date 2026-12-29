package kachina

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const (
	burstHitmark = 35
	burstCD      = 18 * 60
	fieldKey     = "kachina-turbo-drill-field"
	fieldDur     = 12 * 60
	// the size of the field is not in the ability file; the hit that creates it has this radius
	fieldRadius = 6
)

func init() {
	burstFrames = frames.InitAbilSlice(75)
	burstFrames[action.ActionAttack] = 56
	burstFrames[action.ActionCharge] = 56
	burstFrames[action.ActionSkill] = 53
	burstFrames[action.ActionDash] = 53
	burstFrames[action.ActionJump] = 53
	burstFrames[action.ActionSwap] = 50
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	// Turbo Twirly is called to her side
	c.removeTwirly()
	c.c2OnBurst()

	c.QueueCharTask(func() {
		center := info.CalcOffsetPoint(c.Core.Combat.Player().Pos(), info.Point{Y: 2.5}, c.Core.Combat.Player().Direction())
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Time to Get Serious!",
			AttackTag:        attacks.AttackTagElementalBurst,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeBlunt,
			Element:          attributes.Geo,
			Durability:       25,
			Mult:             burst[c.TalentLvlBurst()],
			UseDef:           true,
			HitlagFactor:     0.05,
			HitlagHaltFrames: 0.02 * 60,
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(center, nil, fieldRadius), 0, 0)

		c.fieldSrc = c.Core.F
		c.fieldCenter = center
		c.AddStatus(fieldKey, fieldDur, false)
		c.c4Tick(c.fieldSrc)

		if !c.mounted && c.nightsoulState.HasBlessing() {
			c.placeTwirly(center)
		}
		c.c1Absorb()
	}, burstHitmark)

	c.SetCDWithDelay(action.ActionBurst, burstCD, 1)
	c.ConsumeEnergy(4)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

func (c *char) inField(pos info.Point) bool {
	return c.StatusIsActive(fieldKey) && pos.Distance(c.fieldCenter) <= fieldRadius
}
