package anastasya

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

var (
	burstLoveFrames  []int
	burstHonorFrames []int

	skillTriumphFrames []int

	skillDoomFrames   [3][]int
	skillDoomHitmarks = [3][]int{{5, 10, 15, 25, 30, 35}, {19}, {74}}
)

const (
	burstLoveHitmark    = 105
	burstLoveKey        = "anastasya-burst-love"
	burstLoveFreezeKey  = "anastasya-burst-love-crown-freeze"
	burstLoveDur        = 20 * 60
	burstHonorSeal      = 100
	burstHonorHitmark   = 116
	skillTriumphHitmark = 28
	burstRadius         = 7
)

func init() {
	burstLoveFrames = frames.InitAbilSlice(109)
	burstHonorFrames = frames.InitAbilSlice(108)
	burstHonorFrames[action.ActionSwap] = 106

	skillTriumphFrames = frames.InitAbilSlice(26)

	skillDoomFrames[0] = frames.InitAbilSlice(34)
	skillDoomFrames[1] = frames.InitAbilSlice(45)
	skillDoomFrames[2] = frames.InitAbilSlice(100)
}

func (c *char) Burst(_ map[string]int) (action.Info, error) {
	c.ConsumeEnergy(7)
	c.SetCD(action.ActionBurst, 18*60)

	if c.getBlessing() == honor {
		return c.burstHonor()
	}
	return c.burstLove()
}

func (c *char) burstInit() {
	for _, char := range c.Core.Player.Chars() {
		char.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(burstLoveKey+"-buff", -1),
			Amount: func(ai info.AttackInfo) float64 {
				if !ai.AttackTag.IsStellar() || !c.StatusIsActive(burstLoveKey) {
					return 0
				}
				return burstLoveStellar[c.TalentLvlBurst()]
			},
		})
	}
}

func (c *char) burstLove() (action.Info, error) {
	// the crown's timer stands still during the animation and for burstLoveDur after it
	c.ExtendStatus(skillTapKey, burstLoveHitmark)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "To the New World",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       burstLove[c.TalentLvlBurst()],
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstRadius), 0, 0)

		c.AddStatus(burstLoveKey, burstLoveDur, true)
		c.ExtendStatus(skillTapKey, burstLoveDur-c.StatusDuration(burstLoveFreezeKey))
		c.AddStatus(burstLoveFreezeKey, burstLoveDur, true)
		c.startSeal(love)
	}, burstLoveHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstLoveFrames),
		AnimationLength: burstLoveFrames[action.InvalidAction],
		CanQueueAfter:   burstLoveFrames[action.ActionSkill], // earliest cancel
		State:           action.BurstState,
	}, nil
}

// endLove is what switching to the Blessing of Honor does to the love burst
func (c *char) endLove() {
	c.endSeal()
	c.triumphReady = false
	c.DeleteStatus(skillTapKey)
	c.DeleteStatus(burstLoveKey)
	c.DeleteStatus(burstLoveFreezeKey)
}

func (c *char) burstLoveCrownHit() {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Palestar Crown (Burst)",
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
	}
	c.toStellarWithDefault(&ai, burstLoveCrownSSC[c.TalentLvlBurst()], burstLoveCrownSSw[c.TalentLvlBurst()])
	c.Core.QueueAttack(ai, c.crownArea(), 0, 0)
}

func (c *char) queueTriumph(abil string, mult float64, center func() info.Target, hitmark int) {
	c.Core.Tasks.Add(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       abil,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
		}
		c.toStellarWithDefault(
			&ai,
			burstLoveTriumphSSC[c.TalentLvlBurst()]*mult,
			burstLoveTriumphSSw[c.TalentLvlBurst()]*mult,
		)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(center(), nil, burstRadius), 0, 0)
	}, hitmark)
}

func (c *char) skillTriumph() (action.Info, error) {
	c.triumphReady = false
	c.endSeal()
	c.queueTriumph("Triumph", 1, c.Core.Combat.Player, skillTriumphHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillTriumphFrames),
		AnimationLength: skillTriumphFrames[action.InvalidAction],
		CanQueueAfter:   skillTriumphFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) burstHonor() (action.Info, error) {
	// the blessing's timer stands still during the animation too
	c.ExtendStatus(skillHoldKey, burstHonorSeal)
	c.QueueCharTask(func() { c.startSeal(honor) }, burstHonorSeal)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "The Evernight Yields to Dawn",
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
		}
		mult := 1 + c.c2MultBonus()
		c.toStellarWithDefault(&ai, burstHonorSSC[c.TalentLvlBurst()]*mult, burstHonorSSw[c.TalentLvlBurst()]*mult)
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstRadius), 0, 0)
	}, burstHonorHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstHonorFrames),
		AnimationLength: burstHonorFrames[action.InvalidAction],
		CanQueueAfter:   burstHonorFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) burstHonorOnAttack(counter int) {
	if !c.seal.active || c.seal.blessing != honor {
		return
	}
	switch counter {
	case 0:
		c.addUnsealPoints(10)
	case 1, 2:
		c.addUnsealPoints(20)
	default:
		c.addUnsealPoints(30)
	}
}

func (c *char) skillDoom(unseal int) (action.Info, error) {
	if c.getBlessing() != honor {
		return action.Info{}, fmt.Errorf("%v: skill[unseal] needs the Blessing of Honor", c.Base.Key)
	}
	char, err := c.checkUnseal(unseal)
	if err != nil {
		return action.Info{}, fmt.Errorf("%v: %w", c.Base.Key, err)
	}

	num := c.seal.dooms
	c.seal.dooms++
	if num == 0 {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Doom 1",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagAnastasyaDoom,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       burstHonorSkill1[c.TalentLvlBurst()] * (1 + c.c2MultBonus()),
		}
		for _, hitmark := range skillDoomHitmarks[0][:5] {
			c.Core.QueueAttack(
				ai,
				combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstRadius),
				hitmark,
				hitmark,
			)
		}
	}
	c.queueDoom(fmt.Sprintf("Doom %v", num+1), num, 1)

	c.unseal(char)
	if c.sealedCount() == 0 {
		c.endSeal()
	}
	c.c6HonorEnd()

	return c.doomInfo(num), nil
}

// queueDoom queues the stellar hit of the num-th (from 0) Doom
func (c *char) queueDoom(abil string, num int, mult float64) {
	c6 := mult > 1
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       abil,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
	}
	mult *= 1 + c.c2MultBonus()
	hitmark := skillDoomHitmarks[num][len(skillDoomHitmarks[num])-1]
	c.QueueCharTask(func() {
		c.toStellarWithDefault(
			&ai,
			burstHonorSkillSSC[num][c.TalentLvlBurst()]*mult,
			burstHonorSkillSSw[num][c.TalentLvlBurst()]*mult,
		)
		c.c6A1Override = c6
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, burstRadius), 0, 0)
		c.c6A1Override = false
	}, hitmark)
}

func (c *char) doomInfo(num int) action.Info {
	return action.Info{
		Frames:          frames.NewAbilFunc(skillDoomFrames[num]),
		AnimationLength: skillDoomFrames[num][action.InvalidAction],
		CanQueueAfter:   skillDoomFrames[num][action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}
}
