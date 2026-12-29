package valeriy

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	chargeFrames []int
	mortarFrames []int
)

const (
	chargeHitmark = 39
	mortarHitmark = 46
	// the shot lands at 62% of the animation, Offensive Directive comes at 70% of it
	directiveStart = 52

	directiveKey    = "valeriy-offensive-directive"
	directiveDur    = 18 * 60
	directiveStacks = 15
)

func init() {
	chargeFrames = frames.InitAbilSlice(50)

	mortarFrames = frames.InitAbilSlice(69)
	mortarFrames[action.ActionSkill] = 68
	mortarFrames[action.ActionDash] = 68
	mortarFrames[action.ActionJump] = 68
	mortarFrames[action.ActionWalk] = 68
	mortarFrames[action.ActionSwap] = 67
}

func (c *char) ChargeAttack(p map[string]int) (action.Info, error) {
	if c.mortarReady() {
		return c.mortarAttack(), nil
	}
	ai := info.AttackInfo{
		ActorIndex:         c.Index(),
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentLvlAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.07 * 60,
		CanBeDefenseHalted: true,
	}
	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), info.Point{Y: 1}, 2.9)
	c.Core.QueueAttack(ai, ap, chargeHitmark, chargeHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(chargeFrames),
		AnimationLength: chargeFrames[action.InvalidAction],
		CanQueueAfter:   chargeFrames[action.ActionSwap],
		State:           action.ChargeAttackState,
	}, nil
}

// mortarAttack is Direct-Fire Mortar: Point-Blank Bombardment
func (c *char) mortarAttack() action.Info {
	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               "Direct-Fire Mortar",
			AdditionalTags:     []attacks.AttackTag{attacks.AttackTagValeriyCannon},
			AttackTag:          attacks.AttackTagExtra,
			ICDTag:             attacks.ICDTagNone,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypePierce,
			Element:            attributes.Electro,
			Durability:         25,
			Mult:               mortar[c.TalentLvlAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.03 * 60,
			CanBeDefenseHalted: true,
		}
		ap := combat.NewBoxHitOnTarget(c.Core.Combat.Player(), info.Point{Y: -2.1}, 5, 10)
		c.Core.QueueAttack(ai, ap, 0, 0, c.c6CB)

		c.directiveMomentum = c.takeMomentum()
		c.c1OnMortar(c.directiveMomentum)
	}, mortarHitmark)

	c.QueueCharTask(func() {
		c.directiveStacks = directiveStacks
		c.AddStatus(directiveKey, directiveDur, false)
	}, directiveStart)

	return action.Info{
		Frames:          frames.NewAbilFunc(mortarFrames),
		AnimationLength: mortarFrames[action.InvalidAction],
		CanQueueAfter:   mortarFrames[action.ActionSwap],
		State:           action.ChargeAttackState,
	}
}

// Offensive Directive adds flat DMG to the active character's Electro hits, or, while Valeriy is in
// Radiance: Stellar-Conduct, to their Electro Stellar-Conduct hits instead.
func (c *char) directiveInit() {
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if c.directiveStacks <= 0 || !c.StatusIsActive(directiveKey) {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.Element != attributes.Electro || atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}

		var scaling float64
		if c.inStellarConduct() {
			if atk.Info.AttackTag != attacks.AttackTagDirectStellarConduct {
				return
			}
			scaling = mortarSSC[c.TalentLvlAttack()] + c.a4Bonus(0.009)
		} else {
			switch atk.Info.AttackTag {
			case attacks.AttackTagNormal,
				attacks.AttackTagExtra,
				attacks.AttackTagPlunge,
				attacks.AttackTagElementalArt,
				attacks.AttackTagElementalArtHold,
				attacks.AttackTagElementalBurst:
			default:
				return
			}
			scaling = mortarElectro[c.TalentLvlAttack()] + c.a4Bonus(0.003)
		}

		amt := scaling * c.TotalAtk()
		c.directiveStacks--
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("offensive directive adding flat dmg", glog.LogPreDamageMod, atk.Info.ActorIndex).
				Write("before", atk.Info.FlatDmg).
				Write("addition", amt).
				Write("stacks_left", c.directiveStacks)
		}
		atk.Info.FlatDmg += amt
	}, directiveKey)
}
