package geo

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	chargeFrames   [][]int
	chargeHitmarks = [][]int{{9, 20}, {14, 25}}
)

const (
	rockfellICDKey      = "travelergeo-rockfell-icd"
	rockfellShieldKey   = "travelergeo-rockfell-shield"
	trueMoonStackICDKey = "travelergeo-truemoon-icd"
)

func init() {
	chargeFrames = make([][]int, 2)
	// Male
	chargeFrames[0] = frames.InitAbilSlice(55)                                       // CA -> N1
	chargeFrames[0][action.ActionSkill] = 37                                         // CA -> E
	chargeFrames[0][action.ActionBurst] = 36                                         // CA -> Q
	chargeFrames[0][action.ActionDash] = chargeHitmarks[0][len(chargeHitmarks[0])-1] // CA -> D
	chargeFrames[0][action.ActionJump] = chargeHitmarks[0][len(chargeHitmarks[0])-1] // CA -> J
	chargeFrames[0][action.ActionSwap] = 44                                          // CA -> Swap

	// Female
	chargeFrames[1] = frames.InitAbilSlice(58)                                       // CA -> N1
	chargeFrames[1][action.ActionSkill] = 34                                         // CA -> E
	chargeFrames[1][action.ActionBurst] = 35                                         // CA -> Q
	chargeFrames[1][action.ActionDash] = chargeHitmarks[1][len(chargeHitmarks[1])-1] // CA -> D
	chargeFrames[1][action.ActionJump] = chargeHitmarks[1][len(chargeHitmarks[1])-1] // CA -> J
	chargeFrames[1][action.ActionSwap] = chargeHitmarks[1][len(chargeHitmarks[1])-1] // CA -> Swap
}

func (c *Traveler) ChargeAttack(p map[string]int) (action.Info, error) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
	}

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 2.2)
	var rockfellCB info.AttackCBFunc
	rockfell := c.trueMoonStacks >= 3 && !c.StatusIsActive(rockfellICDKey)
	if rockfell {
		c.trueMoonStacks = 0
		c.AddStatus(rockfellICDKey, 15*60+chargeHitmarks[c.gender][0], true)
		ai.Element = attributes.Geo
		ai.IgnoreInfusion = true
		ai.ICDTag = attacks.ICDTagTravelerEnhancedCA
		ai.HitlagHaltFrames = 0.05 * 60
		ai.HitlagFactor = 0.05
		ai.CanBeDefenseHalted = true
		ap = combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3.2)
		rockfellCB = c.rockfellCB
	}

	for i, mult := range charge[c.gender] {
		ai.Mult = mult[c.TalentLvlAttack()]
		ai.Abil = fmt.Sprintf("Charge %v", i)
		if rockfell {
			ai.Mult += 1.2
			ai.Abil += " (Rockfell)"
		}
		c.Core.QueueAttack(
			ai,
			ap,
			chargeHitmarks[c.gender][i],
			chargeHitmarks[c.gender][i],
			rockfellCB,
		)
	}

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames[c.gender]),
		AnimationLength: chargeFrames[c.gender][action.InvalidAction],
		CanQueueAfter:   chargeHitmarks[c.gender][len(chargeHitmarks[c.gender])-1],
		State:           action.ChargeAttackState,
	}, nil
}

// Charged Attack: Rockfell also increases the party's Shield Strength by 20% for 15s on hit.
func (c *Traveler) rockfellCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	c.Core.Player.Shields.AddShieldBonusMod(rockfellShieldKey, 15*60, func() (float64, bool) { return 0.2, false })
}

// When a party member gains a shield or a Geo Construct is created, the Traveler gains 1 stack of
// Blade of Archaic Petra. Max 3 stacks, 1 stack per second. A Charged Attack at 3 stacks consumes
// them to become Charged Attack: Rockfell: Geo DMG, increased by 120% of ATK, once every 15s.
func (c *Traveler) trueMoonInit() {
	if !c.trueMoonBuff {
		return
	}

	addStack := func(args ...any) {
		if c.StatusIsActive(trueMoonStackICDKey) {
			return
		}
		c.AddStatus(trueMoonStackICDKey, 60, true)
		c.trueMoonStacks = min(c.trueMoonStacks+1, 3)
	}
	c.Core.Events.Subscribe(event.OnShielded, addStack, "travelergeo-truemoon-shield")
	c.Core.Events.Subscribe(event.OnConstructSpawned, addStack, "travelergeo-truemoon-construct")
}
