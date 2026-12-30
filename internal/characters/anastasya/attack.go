package anastasya

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// Frames come from the times of hits in a recording of game 7.3, 60 fps: the buttons were pressed again and again,
// 5 strings in honor (within 1 frame of each other), 9 to 67 gaps of every kind with the bow (within about 2 of the median).
// Only hits are seen. Where between two hits the next attack starts is an assumption, the time from hit to hit is not.
var (
	attackFrames   [][]int
	attackHitmarks = [][]int{{12}, {15}, {11, 13}, {15, 15, 17}, {17}}

	attackHonorFrames      [][]int
	attackHonorHitmarks    = [][]int{{7}, {6, 6 + 15}, {14}, {12, 12 + 15, 12 + 15 + 8}, {32, 32 + 9, 32 + 9 + 9}}
	attackHonorHitHaltTime = []float64{0.02, 0.03, 0.03, 0.03, 0.03}
)

const normalHitNum = 5

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 17)
	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 37)
	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][1], 24)
	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][2], 58)
	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4][0], 41)

	attackHonorFrames = make([][]int, normalHitNum)

	attackHonorFrames[0] = frames.InitNormalCancelSlice(attackHonorHitmarks[0][0], 16)
	attackHonorFrames[1] = frames.InitNormalCancelSlice(attackHonorHitmarks[1][1], 31)
	attackHonorFrames[2] = frames.InitNormalCancelSlice(attackHonorHitmarks[2][0], 30)
	attackHonorFrames[3] = frames.InitNormalCancelSlice(attackHonorHitmarks[3][2], 42)
	attackHonorFrames[4] = frames.InitNormalCancelSlice(attackHonorHitmarks[4][2], 75)
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.getBlessing() == honor {
		return c.attackHonor(p)
	}
	counter := c.NormalCounter
	travel, ok := p["travel"]
	if !ok {
		travel = 10
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       fmt.Sprintf("Normal %v", counter),
		AttackTag:  attacks.AttackTagNormal,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Physical,
		Mult:       attack[counter][c.TalentLvlAttack()],
		Durability: 25,
	}

	for _, delay := range attackHitmarks[counter] {
		c.Core.QueueAttack(
			ai,
			combat.NewBoxHit(
				c.Core.Combat.Player(),
				c.Core.Combat.PrimaryTarget(),
				info.Point{Y: -0.5},
				0.1,
				1,
			),
			delay,
			delay+travel,
		)
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[counter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[counter][len(attackHitmarks[counter])-1],
		State:           action.NormalAttackState,
	}, nil
}

func (c *char) attackHonorArea(counter, hit int) info.AttackPattern {
	player := c.Core.Combat.Player()
	switch {
	case counter == 0:
		return combat.NewBoxHitOnTarget(player, nil, 6.5, 4)
	case counter == 1:
		return combat.NewCircleHitOnTarget(player, info.Point{X: 1}, 3.8)
	case counter == 2:
		return combat.NewBoxHitOnTarget(player, info.Point{X: 0.5}, 5.5, 7.5)
	case counter == 3 && hit < 2:
		return combat.NewCircleHitOnTarget(player, info.Point{X: 1.5}, 4)
	case counter == 3:
		return combat.NewBoxHitOnTarget(player, nil, 7.5, 10)
	default:
		return combat.NewBoxHitOnTarget(player, nil, 11, 6)
	}
}

func (c *char) attackHonor(_ map[string]int) (action.Info, error) {
	counter := c.NormalCounter
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             fmt.Sprintf("Normal %v", counter),
		AttackTag:        attacks.AttackTagNormal,
		ICDTag:           attacks.ICDTagAnastasyaHonorNA,
		ICDGroup:         attacks.ICDGroupAnastasyaHonorNA,
		StrikeType:       attacks.StrikeTypePierce,
		Element:          attributes.Cryo,
		Mult:             skillAttack[counter][c.TalentLvlSkill()] * (1 + c.c2MultBonus()),
		HitlagFactor:     0.01,
		HitlagHaltFrames: attackHonorHitHaltTime[counter] * 60,
		Durability:       25,
	}

	if counter == 4 {
		ai.IsDeployable = true
	}

	for i, delay := range attackHonorHitmarks[counter] {
		if i == len(attackHonorHitmarks[counter])-1 {
			sscMult := skillAttackSSC[counter][c.TalentLvlSkill()] * (1 + c.c2MultBonus())
			sswMult := skillAttackSSw[counter][c.TalentLvlSkill()] * (1 + c.c2MultBonus())
			c.toStellar(&ai, sscMult, sswMult)
		}
		c.Core.QueueAttack(ai, c.attackHonorArea(counter, i), delay, delay)
	}

	c.burstHonorOnAttack(counter)

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackHonorFrames),
		AnimationLength: attackHonorFrames[counter][action.InvalidAction],
		CanQueueAfter:   attackHonorHitmarks[counter][len(attackHonorHitmarks[counter])-1],
		State:           action.NormalAttackState,
	}, nil
}
