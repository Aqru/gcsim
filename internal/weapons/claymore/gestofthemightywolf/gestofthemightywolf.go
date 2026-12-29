package gestofthemightywolf

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Weapon struct {
	Index               int
	char                *character.CharWrapper
	core                *core.Core
	refine              int
	stacks              int
	mod                 []float64
	isHexereiSecretRite bool
}

const (
	gestAttackSpeedKey = "gest-of-the-mighty-wolf-atkspd"
	gestStacksKey      = "gest-of-the-mighty-wolf-stacks"
	gestNormalICDKey   = "gest-of-the-mighty-wolf-normal-icd"
)

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

func (w *Weapon) Init() error {
	w.isHexereiSecretRite = w.core.Player.GetHexereiCount() >= 2
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		char:   char,
		core:   c,
		refine: p.Refine,
		mod:    make([]float64, attributes.EndStatType),
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.AtkSpd] = 0.1
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase(gestAttackSpeedKey, -1),
		AffectedStat: attributes.AtkSpd,
		Amount: func() []float64 {
			if c.Player.StartingState() != action.NormalAttackState {
				return nil
			}
			return m
		},
	})

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if w.core.Player.Active() != char.Index() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagNormal {
			return
		}
		// 0.01s: one stack per hit, however many enemies it lands on. That is less than a frame, and a
		// status is still active on its expiry frame, so 0 blocks only this frame: hits of one attack
		// can be 1 frame apart
		if char.StatusIsActive(gestNormalICDKey) {
			return
		}
		char.AddStatus(gestNormalICDKey, 0, false)
		w.addStacks("normal", 1)
	}, fmt.Sprintf("gest-of-the-mighty-wolf-on-normal-attack-%v", char.Base.Key.String()))

	c.Events.Subscribe(event.OnStateChange, func(args ...any) {
		next := args[1].(action.AnimationState)
		segmented := args[2].(bool)

		if w.core.Player.Active() != char.Index() {
			return
		}
		if next == action.ChargeAttackState && !segmented {
			w.addStacks("charge", 2)
		}
	}, fmt.Sprintf("gest-of-the-mighty-wolf-on-charge-%v", char.Base.Key.String()))

	c.Events.Subscribe(event.OnSkill, func(args ...any) {
		if w.core.Player.Active() != char.Index() {
			return
		}
		w.addStacks("skill", 2)
	}, fmt.Sprintf("gest-of-the-mighty-wolf-on-skill-%v", char.Base.Key.String()))

	return w, nil
}

func (w *Weapon) addStacks(src string, amt int) {
	if !w.char.StatModIsActive(gestStacksKey) {
		w.stacks = 0
	}

	w.char.AddStatMod(character.StatMod{
		Base: modifier.NewBase(gestStacksKey, 4*60),
		Amount: func() []float64 {
			w.mod[attributes.DmgP] = (0.055 + 0.02*float64(w.refine)) * float64(w.stacks)

			if !w.isHexereiSecretRite {
				return w.mod
			}

			w.mod[attributes.CD] = (0.055 + 0.02*float64(w.refine)) * float64(w.stacks)

			return w.mod
		},
	})

	w.stacks = min(4, w.stacks+amt)
	if w.core.Flags.LogDebug {
		w.core.Log.NewEvent(fmt.Sprintf("gest adding %v-stack", src), glog.LogWeaponEvent, w.char.Index()).
			Write("stacks", w.stacks)
	}
}
