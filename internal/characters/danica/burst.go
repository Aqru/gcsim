package danica

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

var (
	burstHitmarks    = []int{102, 102 + 11, 102 + 11 + 14, 102 + 11 + 14 + 15, 102 + 11 + 14 + 15 + 26}
	burstDura        = []info.Durability{25, 0, 25, 0, 25}
	burstHitHaltTime = []float64{0.03, 0.02, 0.02, 0.03, 0.06}
	burstFrames      []int
)

const (
	burstKey       = "danica-burst"
	burstBuffKey   = burstKey + "-buff"
	burstDur       = 20 * 60
	formalInterval = 0.1 * 60
)

func init() {
	burstFrames = frames.InitAbilSlice(100) // Q -> Walk
	burstFrames[action.ActionSwap] = 100
	burstFrames[action.ActionAttack] = 100
	burstFrames[action.ActionCharge] = 100
	burstFrames[action.ActionSkill] = 100
	burstFrames[action.ActionDash] = 100
	burstFrames[action.ActionJump] = 100
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	burstSSC := map[int][]float64{0: burst1SSC, 4: burst5SSC}
	for i, delay := range burstHitmarks {
		c.QueueCharTask(func() {
			ai := info.AttackInfo{
				ActorIndex:       c.Index(),
				Abil:             "Burst",
				AttackTag:        attacks.AttackTagElementalBurst,
				ICDTag:           attacks.ICDTagNone,
				ICDGroup:         attacks.ICDGroupDefault,
				StrikeType:       attacks.StrikeTypeDefault,
				Element:          attributes.Electro,
				Durability:       burstDura[i],
				Mult:             burst[i][c.TalentLvlBurst()],
				HitlagFactor:     0.01,
				HitlagHaltFrames: burstHitHaltTime[i] * 60,
				IsDeployable:     true,
			}
			switch i {
			case 0:
				ai.StrikeType = attacks.StrikeTypeBlunt
				ai.PoiseDMG = 60
			case 4:
				ai.StrikeType = attacks.StrikeTypeBlunt
				ai.PoiseDMG = 90
			}

			c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7), 0, 0)

			if c.getRadiance() == radianceNone {
				return
			}

			switch i {
			case 0, 4:
				c.toStellar(&ai, burstSSC[i][c.TalentLvlBurst()])
				c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 7), 1, 1)
			}
		}, delay)
	}

	// the enhancements run from the start of the animation
	c.formalFilled = false
	c.formalAtk = 0
	c.formalSrc = c.Core.F
	c.AddStatus(burstKey, burstDur, true)
	c.formalTick(c.formalSrc)

	c.SetCD(action.ActionBurst, 18*60)
	c.ConsumeEnergy(8)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionDash], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) formalActive() bool {
	return c.StatusIsActive(burstKey) && c.getRadiance() == radianceStellarConduct
}

// formalTick follows radiance and form while the burst's enhancements last. The ATK bonus is
// fixed at the moment both conditions come together.
func (c *char) formalTick(src int) {
	if c.formalSrc != src || !c.StatusIsActive(burstKey) {
		if c.formalSrc == src {
			c.formalAtk = 0
		}
		return
	}
	on := c.getRadiance() == radianceStellarConduct
	switch {
	case !on || c.form != formGuard:
		c.formalAtk = 0
	case c.formalAtk == 0:
		mult := c.c1FormalMult(formGuard)
		atk := c.SelectStat(true, attributes.BaseATK, attributes.ATKP, attributes.ATK).TotalATK()
		c.formalAtk = min(atk*burstATKBonus[c.TalentLvlBurst()], burstMaxATKBonus[c.TalentLvlBurst()]) * mult
	}
	if on && c.form == formCleaner && !c.formalFilled {
		c.formalFilled = true
		c.addWill(willMax)
	}
	c.QueueCharTask(func() { c.formalTick(src) }, formalInterval)
}

func (c *char) burstInit() {
	m := make([]float64, attributes.EndStatType)
	for _, char := range c.Core.Player.Chars() {
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(burstBuffKey, -1),
			Extra:        true,
			AffectedStat: attributes.ATK,
			Amount: func() []float64 {
				if c.formalAtk == 0 {
					return nil
				}
				m[attributes.ATK] = c.formalAtk
				return m
			},
		})
	}
}
