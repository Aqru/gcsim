package flowerwreathedfeathers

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

const (
	buffStatus    = "flowerwreathedfeathers"
	stackInterval = 0.5 * 60
	maxStacks     = 6
)

type Weapon struct {
	Index int

	c      *core.Core
	char   *character.CharWrapper
	stacks int

	aiming   bool
	aimSrc   int // frame the stacking started, -1 after the shot is released
	leaveSrc int // frame Aiming Mode was last left
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

// Decreases Gliding Stamina consumption by 15%. When using Aimed Shots, the DMG dealt by Charged Attacks
// increases by 6% every 0.5s. This effect can stack up to 6 times and will be removed 10s after leaving
// Aiming Mode.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		c:        c,
		char:     char,
		leaveSrc: -1,
	}
	r := p.Refine

	// "Gliding Stamina consumption" not implemented

	m := make([]float64, attributes.EndStatType)
	buff := 0.045 + 0.015*float64(r)
	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase(buffStatus, -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.AttackTag != attacks.AttackTagExtra {
				return nil
			}
			m[attributes.DmgP] = buff * float64(w.stacks)
			return m
		},
	})

	c.Events.Subscribe(event.OnStateChange, func(args ...any) {
		aiming := args[1].(action.AnimationState) == action.AimState
		if c.Player.Active() != char.Index() || aiming == w.aiming {
			return
		}
		w.aiming = aiming

		if !aiming {
			w.leaveSrc = c.F
			char.QueueCharTask(w.clearBuff(w.leaveSrc), 10*60)
			return
		}
		// back to back aimed shots go through Idle for 0 frames, Aiming Mode is not left
		if w.leaveSrc == c.F && w.aimSrc >= 0 {
			return
		}
		w.aimSrc = c.F
		char.QueueCharTask(w.addStack(w.aimSrc), stackInterval)
	}, fmt.Sprintf("flower-wreathed-state-%v", char.Base.Key.String()))

	// Chasca's volley flies for many frames in the same aim animation, no stacks in the middle of it
	c.Events.Subscribe(event.OnAimRelease, func(args ...any) {
		if args[0].(int) == char.Index() {
			w.aimSrc = -1
		}
	}, fmt.Sprintf("flower-wreathed-release-%v", char.Base.Key.String()))

	return w, nil
}

func (w *Weapon) addStack(src int) func() {
	return func() {
		// leaving on this very frame still completes the interval
		if w.aimSrc != src || (!w.aiming && w.leaveSrc != w.c.F) {
			return
		}
		if w.stacks < maxStacks {
			w.stacks++
			w.c.Log.NewEvent("flower-wreathed feathers proc'd", glog.LogWeaponEvent, w.char.Index()).
				Write("stacks", w.stacks)
		}
		w.char.QueueCharTask(w.addStack(src), stackInterval)
	}
}

func (w *Weapon) clearBuff(src int) func() {
	return func() {
		if w.aiming || w.leaveSrc != src {
			return
		}

		w.stacks = 0
		w.c.Log.NewEvent("flower-wreathed feathers cleared", glog.LogWeaponEvent, w.char.Index()).
			Write("stacks", w.stacks)
	}
}
