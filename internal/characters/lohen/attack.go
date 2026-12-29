package lohen

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	attackFrames          [][]int
	attackHitmarks        = [][]int{{8}, {16}, {13, 13 + 11, 13 + 11 + 11}, {10}, {18, 18 + 20}}
	attackHitlagHaltFrame = [][]float64{{0.03}, {0.03}, {0, 0, 0.03}, {0.03}, {0, 0.09}}
	attackHitboxes        = [][][]float64{
		{{1.2, 3}},
		{{1.6, 3.3}},
		{{1.2, 3.3}, {1.2, 3.3}, {1.2, 3.3}},
		{{1.6, 3.3}},
		{{1.6, 3.3}, {1.2, 3.3}},
	}
)

const (
	normalHitNum = 5
)

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 26)
	attackFrames[0][action.ActionAttack] = 12
	attackFrames[0][action.ActionCharge] = 12

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 39)
	attackFrames[1][action.ActionAttack] = 23
	attackFrames[1][action.ActionCharge] = 18

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][2], 55)
	attackFrames[2][action.ActionAttack] = 37
	attackFrames[2][action.ActionCharge] = 36

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 46)
	attackFrames[3][action.ActionAttack] = 30
	attackFrames[3][action.ActionCharge] = 16

	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4][1], 73)
	attackFrames[4][action.ActionAttack] = 69
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	mode := c.StatusIsActive(skillKey)
	n := c.NormalCounter

	for i, hitmark := range attackHitmarks[n] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSpear,
			Element:            attributes.Physical,
			Durability:         25,
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
			CanBeDefenseHalted: true,
		}
		// the three hits of N3 have one multiplier
		row := min(i, len(attack[n])-1)
		var cbs []info.AttackCBFunc
		if mode {
			ai.Abil += " (Masterstroke)"
			ai.Element = attributes.Cryo
			ai.IgnoreInfusion = true
			ai.Mult = skillAttack[n][row][c.TalentLvlSkill()]
			cbs = []info.AttackCBFunc{c.particleCB, c.joyCB(joyAttackKey), c.c2CB}
		} else {
			ai.Mult = attack[n][row][c.TalentLvlAttack()]
		}

		ap := combat.NewBoxHitOnTarget(c.Core.Combat.Player(), nil, attackHitboxes[n][i][0], attackHitboxes[n][i][1])
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0, cbs...)
		}, hitmark)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[n][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[n][len(attackHitmarks[n])-1],
		State:           action.NormalAttackState,
	}, nil
}
