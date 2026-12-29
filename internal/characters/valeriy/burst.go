package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var burstFrames []int

const (
	burstHitmark = 47
	burstCD      = 15 * 60

	// The shells fall in salvos of 3. The game picks one of 6 patterns for each salvo.
	salvoStart    = burstHitmark + 6 + 60 // the emitter appears at 90% of the animation, then waits 1s
	salvoInterval = 2 * 60
	salvoCount    = 7 // 12s, one every 2s from the start
	shellDelay    = 9
	// the emitter keeps counting hits for A1 a bit longer than it fires
	burstListenDur = 14 * 60

	burstKey = "valeriy-burst"
	// an enemy that was just aimed at is not aimed at again for 0.9s
	shellMarkKey = "valeriy-shell-mark"
	shellMarkDur = 54
)

// when the second and the third shell of a salvo are aimed
var salvoPatterns = [][2]int{{28, 58}, {40, 67}, {29, 70}, {37, 73}, {22, 76}, {43, 79}}

func init() {
	burstFrames = frames.InitAbilSlice(58)
	burstFrames[action.ActionAttack] = 56
	burstFrames[action.ActionWalk] = 57
	burstFrames[action.ActionSwap] = 56
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	src := c.Core.F
	c.burstSrc = src
	c.DeleteStatus(burstKey)

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Lightning Salvo",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentLvlBurst()],
	}
	c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6.5), burstHitmark, burstHitmark)

	c.Core.Tasks.Add(func() {
		if c.burstSrc != src {
			return
		}
		c.a1Gained = 0
		c.AddStatus(burstKey, burstListenDur, false)

		center := info.CalcOffsetPoint(c.Core.Combat.Player().Pos(), info.Point{Y: 2.3}, c.Core.Combat.Player().Direction())
		for i := range salvoCount {
			c.Core.Tasks.Add(func() { c.salvo(src, center) }, i*salvoInterval)
		}
	}, salvoStart)

	c.SetCD(action.ActionBurst, burstCD)
	c.ConsumeEnergy(7)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap],
		State:           action.BurstState,
	}, nil
}

func (c *char) salvo(src int, center info.Point) {
	pattern := salvoPatterns[c.Core.Rand.Intn(len(salvoPatterns))]
	for _, d := range []int{0, pattern[0], pattern[1]} {
		c.Core.Tasks.Add(func() {
			if c.burstSrc == src {
				c.shell(center)
			}
		}, d)
	}
}

// shell aims at a random enemy within 10m that was not aimed at lately. Without one it falls anywhere
// around, so against a single enemy a part of the shells misses.
func (c *char) shell(center info.Point) {
	pos := info.CalcRandomPointFromCenter(center, 2, 10, c.Core.Rand)
	target := c.Core.Combat.RandomEnemyWithinArea(
		combat.NewCircleHitOnTarget(center, nil, 10),
		func(e info.Enemy) bool { return !e.StatusIsActive(shellMarkKey) },
	)
	if target != nil {
		target.AddStatus(shellMarkKey, shellMarkDur, false)
		pos = target.Pos()
	}
	pos = info.CalcRandomPointFromCenter(pos, 0, 1.2, c.Core.Rand)

	c.Core.Tasks.Add(func() {
		ai := info.AttackInfo{
			ActorIndex:     c.Index(),
			Abil:           "Thunderburst Shell",
			AdditionalTags: []attacks.AttackTag{attacks.AttackTagValeriyCannon},
			AttackTag:      attacks.AttackTagElementalBurst,
			ICDTag:         attacks.ICDTagElementalBurst,
			ICDGroup:       attacks.ICDGroupValeriyBurst,
			StrikeType:     attacks.StrikeTypePierce,
			Element:        attributes.Electro,
			Durability:     25,
			Mult:           burstShell[c.TalentLvlBurst()],
		}
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(pos, nil, 3), 0, 0, c.c6CB)
	}, shellDelay)
}
