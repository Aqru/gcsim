package nefer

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
	attackFrames          [][]int
	attackHitmarks        = [][]int{{10}, {8}, {10, 26}, {22}}
	attackHitlagHaltFrame = []float64{0.035, 0.035, 0.03, 0.05}
	attackHitboxes        = [][][]float64{{{1.5}}, {{2, 3.5}}, {{2.1}, {2.5, 3}}, {{2.5}}}
	attackOffsets         = [][]float64{{0.5}, {0}, {1.2, -0.3}, {1}}
)

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 40)
	attackFrames[0][action.ActionAttack] = 15
	attackFrames[0][action.ActionWalk] = 33

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 38)
	attackFrames[1][action.ActionAttack] = 20
	attackFrames[1][action.ActionWalk] = 34

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][1], 62)
	attackFrames[2][action.ActionAttack] = 49
	attackFrames[2][action.ActionWalk] = 50

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 63)
	attackFrames[3][action.ActionAttack] = 51
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	n := c.NormalCounter
	for i, hitmark := range attackHitmarks[n] {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             fmt.Sprintf("Normal %v", n),
			AttackTag:        attacks.AttackTagNormal,
			ICDTag:           attacks.ICDTagNormalAttack,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Dendro,
			Durability:       25,
			HitlagFactor:     0.01,
			HitlagHaltFrames: attackHitlagHaltFrame[n] * 60,
			Mult:             attack[n][c.TalentLvlAttack()],
		}
		offset := info.Point{Y: attackOffsets[n][i]}
		box := attackHitboxes[n][i]
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), offset, box[0])
		if len(box) == 2 {
			ap = combat.NewBoxHitOnTarget(c.Core.Combat.Player(), offset, box[0], box[1])
		}
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0)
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
