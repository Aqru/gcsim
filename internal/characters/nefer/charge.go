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

const (
	chargeWindup    = 20
	chargeHitmark   = 24
	chargeStam      = 50.0
	chargeStamDance = 25.0

	slitherMaxDur = 150
	slitherStam   = 18.15 / 60

	phantasmDewFrame = 9
	phantasmLength   = 105
)

var (
	chargeFrames []int

	phantasmFrames       []int // after Nefer's second hit
	phantasmCancelFrames []int // after her first hit

	phantasmNeferHitmarks = []int{10, 61}
	phantasmNeferHitlag   = []float64{0.06, 0.08}
	phantasmNeferRadius   = []float64{1, 2.75}
	phantasmNeferOffset   = []float64{1, 2.75}

	phantasmShadeHitmarks = []int{29, 37, 61}
	phantasmShadeHitlag   = []float64{0, 0, 0.08}
	phantasmShadeRadius   = []float64{3.3, 3.3, 4}
	phantasmShadeOffset   = []info.Point{{X: 0.3, Y: 1}, {X: -0.3, Y: 1}, {Y: 2.75}}
)

func init() {
	chargeFrames = frames.InitAbilSlice(72)
	chargeFrames[action.ActionAttack] = 29
	chargeFrames[action.ActionSkill] = 48
	chargeFrames[action.ActionBurst] = 48
	chargeFrames[action.ActionDash] = 48
	chargeFrames[action.ActionJump] = 48
	chargeFrames[action.ActionWalk] = 71
	chargeFrames[action.ActionSwap] = 28

	phantasmFrames = frames.InitAbilSlice(phantasmLength)
	phantasmFrames[action.ActionAttack] = 69
	phantasmFrames[action.ActionCharge] = 65
	phantasmFrames[action.ActionSkill] = phantasmNeferHitmarks[1]
	phantasmFrames[action.ActionBurst] = phantasmNeferHitmarks[1]
	phantasmFrames[action.ActionDash] = phantasmNeferHitmarks[1]
	phantasmFrames[action.ActionJump] = phantasmNeferHitmarks[1]
	phantasmFrames[action.ActionSwap] = phantasmNeferHitmarks[1]

	phantasmCancelFrames = append([]int(nil), phantasmFrames...)
	phantasmCancelFrames[action.ActionSkill] = phantasmNeferHitmarks[0]
	phantasmCancelFrames[action.ActionBurst] = phantasmNeferHitmarks[0]
	phantasmCancelFrames[action.ActionDash] = phantasmNeferHitmarks[0]
	phantasmCancelFrames[action.ActionJump] = phantasmNeferHitmarks[0]
	phantasmCancelFrames[action.ActionSwap] = phantasmNeferHitmarks[0]
}

func (c *char) canPhantasm() bool {
	return c.StatusIsActive(shadowDanceKey) && c.phantasmCharges > 0 && c.Core.Player.Dew() > 0
}

func (c *char) chargeStamCost() float64 {
	if c.StatusIsActive(shadowDanceKey) {
		return chargeStamDance
	}
	return chargeStam
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a != action.ActionCharge {
		return c.Character.ActionStam(a, p)
	}
	// Slither pays as it goes
	if c.canPhantasm() || p["hold"] > 0 {
		return 0
	}
	return c.chargeStamCost()
}

// chargeAction is one Charged Attack: an optional Slither, then either the regular hit or Phantasm Performance.
type chargeAction struct {
	over     bool  // another action has started
	end      int   // frame of the action on which Slither ends
	finisher []int // cancel frames counted from end

	danceExpiry int // when Shadow Dance would have run out, set by Phantasm Performance
}

func (a *chargeAction) frames(next action.Action) int {
	return a.end + a.finisher[next]
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	windup := chargeWindup
	switch c.Core.Player.CurrentState() {
	case action.NormalAttackState, action.BurstState:
		windup = 0
	}
	act := &chargeAction{finisher: chargeFrames}
	length := chargeFrames[action.InvalidAction]

	switch {
	case c.canPhantasm():
		act.end = windup
		length = windup + phantasmLength
		c.phantasm(act, windup, p["early_cancel"] != 0)
	case p["hold"] > 0:
		act.end = windup + min(p["hold"], slitherMaxDur)
		length = act.end + phantasmLength
		c.QueueCharTask(func() { c.slither(act, windup, p["early_cancel"] != 0) }, windup)
	default:
		c.chargeRelease()
	}

	return action.Info{
		Frames:          act.frames,
		AnimationLength: length,
		CanQueueAfter:   min(windup+phantasmNeferHitmarks[0], chargeFrames[action.ActionSwap]),
		State:           action.ChargeAttackState,
		OnRemoved: func(action.AnimationState) {
			act.over = true
			if act.danceExpiry > 0 && (c.phantasmCharges == 0 || c.Core.F >= act.danceExpiry) {
				c.endShadowDance()
			}
		},
	}, nil
}

// slither runs every frame; at is the current frame of the action.
func (c *char) slither(act *chargeAction, at int, earlyCancel bool) {
	if act.over {
		return
	}
	stamMod := max(1+c.Core.Player.StamPercentMod(action.ActionCharge), 0)

	if c.canPhantasm() {
		act.end = at
		c.phantasm(act, 0, earlyCancel)
		return
	}
	if at >= act.end || c.Core.Player.Stam < slitherStam*stamMod {
		act.end = at
		c.Core.Player.UseStam(min(c.chargeStamCost()*stamMod, c.Core.Player.Stam), action.ActionCharge)
		c.chargeRelease()
		return
	}

	c.Core.Player.UseStam(slitherStam*stamMod, action.ActionCharge)
	c.absorbSeeds()
	c.a4Slither()
	c.QueueCharTask(func() { c.slither(act, at+1, earlyCancel) }, 1)
}

func (c *char) chargeRelease() {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Charge Attack",
			AttackTag:        attacks.AttackTagExtra,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Dendro,
			Durability:       25,
			HitlagFactor:     0.01,
			HitlagHaltFrames: 0.07 * 60,
			Mult:             charge[c.TalentLvlAttack()],
		}
		c.absorbSeeds()
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 3), 0, 0)
	}, chargeHitmark)
}

// phantasm queues Phantasm Performance, which starts in start frames. The shades keep attacking if Nefer cancels
// it, her own second hit does not.
func (c *char) phantasm(act *chargeAction, start int, earlyCancel bool) {
	act.finisher = phantasmFrames
	if earlyCancel {
		act.finisher = phantasmCancelFrames
	}
	c.phantasmCharges--
	// Shadow Dance can't run out in the middle of Phantasm Performance
	act.danceExpiry = c.StatusExpiry(shadowDanceKey)
	if act.danceExpiry < c.Core.F+start+phantasmLength {
		c.AddStatus(shadowDanceKey, start+phantasmLength, true)
	}

	c.QueueCharTask(func() {
		c.Core.Player.ConsumeDew(1)
		c.absorbSeeds()
	}, start+phantasmDewFrame)

	for i, hitmark := range phantasmNeferHitmarks {
		c.QueueCharTask(func() {
			if i > 0 && act.over {
				return
			}
			c.phantasmNefer(i)
		}, start+hitmark)
	}
	for i, hitmark := range phantasmShadeHitmarks {
		c.QueueCharTask(func() {
			ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), phantasmShadeOffset[i], phantasmShadeRadius[i])
			c.phantasmLunarBloom(
				fmt.Sprintf("Phantasm Performance (Shade %v)", i+1),
				shades[i][c.TalentLvlSkill()], phantasmShadeHitlag[i], ap)
		}, start+hitmark)
	}
	c.c6FinalHit(start)
}

func (c *char) phantasmNefer(i int) {
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: phantasmNeferOffset[i]}, phantasmNeferRadius[i])
	if i == 1 && c.Base.Cons >= 6 {
		c.phantasmLunarBloom("Phantasm Performance (Nefer 2)", c6SecondHit, phantasmNeferHitlag[i], ap)
		return
	}
	veil := c.phantasmVeilBonus()
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             fmt.Sprintf("Phantasm Performance (Nefer %v)", i+1),
		AttackTag:        attacks.AttackTagExtra,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		Durability:       25,
		HitlagFactor:     0.01,
		HitlagHaltFrames: phantasmNeferHitlag[i] * 60,
		Mult:             phantasmAtk[i][c.TalentLvlSkill()] * veil,
		FlatDmg:          phantasmEM[i][c.TalentLvlSkill()] * veil * c.Stat(attributes.EM),
	}
	c.Core.QueueAttack(ai, ap, 0, 0)
}

// phantasmLunarBloom deals mult of Nefer's Elemental Mastery as direct Lunar-Bloom damage.
func (c *char) phantasmLunarBloom(name string, mult, hitlag float64, ap info.AttackPattern) {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             name,
		AttackTag:        attacks.AttackTagDirectLunarBloom,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		UseEM:            true,
		IgnoreDefPercent: 1,
		HitlagFactor:     0.01,
		HitlagHaltFrames: hitlag * 60,
		Mult:             (mult + c.c1Mult()) * c.phantasmVeilBonus(),
	}
	c.Core.QueueAttack(ai, ap, 0, 0)
}
