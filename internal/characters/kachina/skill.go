package kachina

import (
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
)

var (
	skillFrames       []int
	skillRecastFrames []int
)

const (
	skillStart  = 11 // Turbo Twirly appears
	skillCD     = 20 * 60
	recastStart = 12
)

func init() {
	skillFrames = frames.InitAbilSlice(57)
	skillFrames[action.ActionAttack] = 56
	skillFrames[action.ActionBurst] = 30
	skillFrames[action.ActionSkill] = 51
	skillFrames[action.ActionDash] = 55
	skillFrames[action.ActionWalk] = 45
	skillFrames[action.ActionSwap] = 44

	skillRecastFrames = frames.InitAbilSlice(30)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if p["recast"] != 0 {
		if !c.twirlyActive() {
			return action.Info{}, errors.New("kachina cannot mount or dismount: Turbo Twirly is not active")
		}
		return c.recast(), nil
	}

	c.QueueCharTask(func() {
		c.nightsoulState.EnterBlessing(twirlyPoints)
		if p["hold"] != 0 {
			c.mount()
			c.c1Absorb()
			return
		}
		c.placeTwirly(c.Core.Combat.Player().Pos())
	}, skillStart)
	c.SetCDWithDelay(action.ActionSkill, skillCD, skillStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionBurst],
		State:           action.SkillState,
	}, nil
}

func (c *char) recast() action.Info {
	if c.mounted {
		c.mounted = false
		c.spend(dismountCost)
		if c.nightsoulState.HasBlessing() {
			c.placeTwirly(c.Core.Combat.Player().Pos())
		}
		c.c1Absorb()
	} else {
		c.QueueCharTask(func() {
			// it may run out of points before she gets on
			if c.twirly != nil {
				c.mount()
				c.c1Absorb()
			}
		}, recastStart)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(skillRecastFrames),
		AnimationLength: skillRecastFrames[action.InvalidAction],
		CanQueueAfter:   skillRecastFrames[action.ActionSwap],
		State:           action.SkillState,
	}
}
