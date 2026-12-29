package danica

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
	attackHitmarks        = [][]int{{27}, {24}, {19, 29}, {41}} // N3's second hit is an estimate
	attackPoiseDMG        = []float64{105.8, 98.1, 115.34, 151.68}
	attackHitlagHaltFrame = []float64{0.10, 0.10, 0.09, 0.15}
	attackHitboxes        = [][]float64{{2}, {2}, {2}, {2, 3}}
	attackOffsets         = []float64{1, 1, 1, -1}
	anchorRadius          = [][]float64{{2.8}, {3.7}, {3.1, 3.4}, {4}}
)

const normalHitNum = 4

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 54)
	attackFrames[0][action.ActionAttack] = 38
	attackFrames[0][action.ActionCharge] = 41

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 66)
	attackFrames[1][action.ActionAttack] = 46
	attackFrames[1][action.ActionCharge] = 48

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][1], 72)
	attackFrames[2][action.ActionAttack] = 31
	attackFrames[2][action.ActionCharge] = 40

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][0], 112)
	attackFrames[3][action.ActionAttack] = 106
	attackFrames[3][action.ActionCharge] = 109
}

func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.anchorActive() {
		if p["hold"] > 0 && c.StatusIsActive(c2EdictKey) {
			return c.c2HoldAttack(), nil
		}
		if c.nextNormal > 0 && c.NormalCounter == 0 {
			c.NormalCounter = c.nextNormal
		}
		return c.anchorAttack(), nil
	}

	for i, delay := range attackHitmarks[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeBlunt,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[c.NormalCounter][c.TalentLvlAttack()],
			PoiseDMG:           attackPoiseDMG[c.NormalCounter],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[c.NormalCounter] * 60,
			CanBeDefenseHalted: i == 0,
		}
		ap := combat.NewCircleHitOnTarget(
			c.Core.Combat.Player(),
			info.Point{Y: attackOffsets[c.NormalCounter]},
			attackHitboxes[c.NormalCounter][0],
		)
		if c.NormalCounter == 3 {
			ap = combat.NewBoxHitOnTarget(
				c.Core.Combat.Player(),
				info.Point{Y: attackOffsets[c.NormalCounter]},
				attackHitboxes[c.NormalCounter][0],
				attackHitboxes[c.NormalCounter][1],
			)
		}
		// need char queue because of potential hitlag from C4
		c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0) }, delay)
	}
	return c.attackInfo(), nil
}

// anchorAttack is the Normal Attack with the Storm Anchor
func (c *char) anchorAttack() action.Info {
	gained := false
	gain := func(a info.AttackCB) {
		// once per attack however many enemies or hits
		if gained || a.Target.Type() != info.TargettableEnemy {
			return
		}
		if c.form == formGuard || !c.anchorActive() || c.Core.Player.Active() != c.Index() {
			return
		}
		gained = true
		c.addWill(willAnchorHit * float64(1+c.a4Stacks))
	}
	for i, delay := range attackHitmarks[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Storm Anchor Normal %v", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeBlunt,
			Element:            attributes.Electro,
			Durability:         25,
			Mult:               skillAttack[c.NormalCounter][c.TalentLvlSkill()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.02 * 60,
			CanBeDefenseHalted: true,
			IgnoreInfusion:     true,
		}
		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, anchorRadius[c.NormalCounter][i])
		c.QueueCharTask(func() { c.Core.QueueAttack(ai, ap, 0, 0, gain) }, delay)
	}
	return c.attackInfo()
}

func (c *char) attackInfo() action.Info {
	defer c.AdvanceNormalIndex()
	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter][len(attackHitmarks[c.NormalCounter])-1],
		State:           action.NormalAttackState,
	}
}
