package nefer

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const burstBonusKey = "nefer-burst-veil-bonus"

var (
	burstFrames   []int
	burstHitmarks = []int{101, 145}
)

func init() {
	burstFrames = frames.InitAbilSlice(131)
	burstFrames[action.ActionAttack] = 119
	burstFrames[action.ActionSkill] = 119
	burstFrames[action.ActionDash] = 120
	burstFrames[action.ActionJump] = 120
	burstFrames[action.ActionWalk] = 119
	burstFrames[action.ActionSwap] = 118
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	c.burstVeilBonus()

	for i, hitmark := range burstHitmarks {
		c.QueueCharTask(func() {
			ai := info.AttackInfo{
				ActorIndex: c.Index(),
				Abil:       fmt.Sprintf("Sacred Vow: True Eye's Phantasm (Hit %v)", i+1),
				AttackTag:  attacks.AttackTagElementalBurst,
				ICDTag:     attacks.ICDTagNeferElementalBurst,
				ICDGroup:   attacks.ICDGroupDefault,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Dendro,
				Durability: 25,
				Mult:       burstAtk[i][c.TalentLvlBurst()],
				FlatDmg:    burstEM[i][c.TalentLvlBurst()] * c.Stat(attributes.EM),
			}
			ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 5}, 6.5)
			c.Core.QueueAttack(ai, ap, 0, 0)
		}, hitmark)
	}

	c.SetCD(action.ActionBurst, 15*60)
	c.ConsumeEnergy(7)

	return action.Info{
		Frames: func(next action.Action) int {
			if next == action.ActionCharge && c.canPhantasm() {
				return 124
			}
			return burstFrames[next]
		},
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

// The burst spends all Veil of Falsehood stacks to deal more damage.
func (c *char) burstVeilBonus() {
	c.DeleteAttackMod(burstBonusKey)
	count := c.veil.Count()
	if count == 0 {
		return
	}
	c.resetVeil()

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = float64(count) * burstVeil[c.TalentLvlBurst()]
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag(burstBonusKey, 10*60),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if atk.Info.AttackTag != attacks.AttackTagElementalBurst {
				return nil
			}
			return m
		},
	})
}
