package vesna

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key = "vesna-c1"
	c2Key = "vesna-c2"
	c6Key = "vesna-c6"

	c6TransposeHitmark = 30
	c6BladeHitmark     = 45
	c6Pinions          = 3
)

var c6Frames []int

func init() {
	c6Frames = frames.InitAbilSlice(60)
}

func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}

	c.AddReactBonusMod(character.ReactBonusMod{
		Base: modifier.NewBase(c1Key, -1),
		Amount: func(ai info.AttackInfo) float64 {
			switch ai.AttackTag {
			case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
			default:
				return 0
			}

			if !c.StatusIsActive(skillKey) {
				return 0
			}
			return 0.2
		},
	})
}

// c1FreeSword: the first Windborne Sword at the highest level costs nothing
func (c *char) c1FreeSword() bool {
	return c.Base.Cons >= 1 && c.swordLvl == swordMaxLvl && c.maxLvlUses == 0
}

func (c *char) c1ExtraUses() int {
	if c.Base.Cons < 1 {
		return 0
	}
	return 1
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}

	if c.Base.Ascension < 1 {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.4

	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(c2Key, -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			if c.a1StackCount() < a1MaxStacks {
				return nil
			}
			return m
		},
	})
}

// c2OnSkill must be called after the stacks are cleared
func (c *char) c2OnSkill() {
	if c.Base.Cons < 2 {
		return
	}

	if c.Base.Ascension < 1 {
		return
	}

	for range a1MaxStacks {
		c.a1AddStack()
	}
}

func (c *char) c4Mult() float64 {
	if c.Base.Cons < 4 {
		return 1.0
	}

	return 3.0
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}

	hook := func(aeInd int, tag attacks.AttackTag) func(args ...any) {
		return func(args ...any) {
			atk := args[aeInd].(*info.AttackEvent)
			if atk.Info.AttackTag != tag {
				return
			}

			if atk.Info.ActorIndex != c.Index() {
				return
			}

			if c.Core.Flags.LogDebug {
				c.Core.Log.NewEvent("Adding vesna c6 stellar swirl elevation", glog.LogCharacterEvent, c.Index()).Write("amt", 0.2)
			}

			atk.Info.Elevation += 0.2
		}
	}

	c.Core.Events.Subscribe(event.OnApplyAttack, hook(0, attacks.AttackTagDirectStellarSwirl), c6Key+"-direct")
	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, hook(1, attacks.AttackTagReactionStellarSwirl), c6Key+"-reaction")
}

func (c *char) c6OnMaxLvlSword() {
	if c.Base.Cons < 6 {
		return
	}

	c.AddStatus(c6Key, 5*60, true)
}

// transpose is Windborne Sword: Transpose, on either Normal Attack or Elemental Skill
func (c *char) transpose() (action.Info, error) {
	c.DeleteStatus(c6Key)

	ai := c.swordAttack("Windborne Sword: Transpose (C6)", 1.5)
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), c6TransposeHitmark, c6TransposeHitmark, c.particleCB)

	c.QueueCharTask(func() {
		ai := c.swordAttack("Windborne Sword: Transpose Spirit Blade (C6)", 2)
		c.toStellar(&ai, 2)
		c.queueBlade(ai, 5, c6BladeHitmark-c6TransposeHitmark)
	}, c6TransposeHitmark)

	c.queuePinions(c6Pinions, c6TransposeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(c6Frames),
		AnimationLength: c6Frames[action.InvalidAction],
		CanQueueAfter:   c6Frames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}
