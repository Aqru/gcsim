package kachina

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const normalHitNum = 4

var (
	attack = [][][]float64{{attack_1}, attack_2, {attack_3}, {attack_4}}

	attackFrames          [][]int
	attackHitmarks        = [][]int{{11}, {14, 18}, {21}, {16}}
	attackHitlagHaltFrame = []float64{0.06, 0.06, 0, 0.01}
	attackDefHalt         = []bool{true, true, false, true}

	mountedHitmarks = []int{38, 36, 35, 34}
	mountedFrames   = [][]int{
		frames.InitNormalCancelSlice(38, 51),
		frames.InitNormalCancelSlice(36, 47),
		frames.InitNormalCancelSlice(35, 46),
		frames.InitNormalCancelSlice(34, 46),
	}
)

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 31)
	attackFrames[0][action.ActionAttack] = 18
	attackFrames[0][action.ActionCharge] = 20

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][1], 52)
	attackFrames[1][action.ActionAttack] = 41
	attackFrames[1][action.ActionCharge] = 41

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][0], 52)
	attackFrames[2][action.ActionAttack] = 44
	attackFrames[2][action.ActionCharge] = 45

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 51)
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.mounted {
		return c.mountedAttack(), nil
	}

	for i, mult := range attack[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               mult[c.TalentLvlAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[c.NormalCounter] * 60,
			CanBeDefenseHalted: attackDefHalt[c.NormalCounter],
		}
		c.Core.QueueAttack(ai, c.attackArea(c.NormalCounter, i), attackHitmarks[c.NormalCounter][i], attackHitmarks[c.NormalCounter][i])
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter][len(attackHitmarks[c.NormalCounter])-1],
		State:           action.NormalAttackState,
	}, nil
}

func (c *char) attackArea(n, i int) info.AttackPattern {
	trg := c.Core.Combat.Player()
	switch {
	case n == 1 && i == 0:
		return combat.NewBoxHitOnTarget(trg, info.Point{Y: -0.3}, 1.8, 2.5)
	case n == 2:
		return combat.NewCircleHitOnTarget(trg, info.Point{Y: 0.4}, 2.3)
	case n == 3:
		return combat.NewBoxHitOnTarget(trg, nil, 1.8, 4)
	default:
		return combat.NewCircleHitOnTargetFanAngle(trg, info.Point{Y: 0.5}, 2, 270)
	}
}

// mountedAttack slams the ground with Turbo Twirly. The points are spent whether it hits or not.
func (c *char) mountedAttack() action.Info {
	n := c.NormalCounter
	c.QueueCharTask(func() {
		pos := info.CalcOffsetPoint(c.Core.Combat.Player().Pos(), info.Point{Y: 0.35}, c.Core.Combat.Player().Direction())
		ai := c.slamInfo("Turbo Twirly (Mounted)", skillMounted[c.TalentLvlSkill()])
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(pos, nil, c.slamRadius(pos)), 0, 0, c.particleCB)
		c.spend(slamCost)
	}, mountedHitmarks[n])

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, mountedFrames),
		AnimationLength: mountedFrames[n][action.InvalidAction],
		CanQueueAfter:   mountedHitmarks[n],
		State:           action.NormalAttackState,
	}
}
