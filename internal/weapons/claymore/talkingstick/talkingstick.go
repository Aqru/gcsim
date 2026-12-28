package talkingstick

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/avatar"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	buffDuration = 15 * 60
	buffCD       = 12 * 60
)

type Weapon struct {
	Index int
	core  *core.Core
	char  *character.CharWrapper
	onCD  map[string]bool
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

// ATK will be increased by 16% for 15s after being affected by Pyro. This effect can be triggered once every 12s.
// All Elemental DMG Bonus will be increased by 12% for 15s after being affected by Hydro, Cryo, Electro, or Dendro.
// This effect can be triggered once every 12s.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		core: c,
		char: char,
		onCD: make(map[string]bool),
	}
	r := float64(p.Refine)

	atk := make([]float64, attributes.EndStatType)
	atk[attributes.ATKP] = 0.12 + 0.04*r

	ele := make([]float64, attributes.EndStatType)
	for i := attributes.PyroP; i <= attributes.DendroP; i++ {
		ele[i] = 0.09 + 0.03*r
	}

	check := func() {
		w.tryBuff("talkingstick-atk", attributes.ATKP, atk, info.ReactionModKeyPyro)
		w.tryBuff("talkingstick-ele", attributes.NoStat, ele,
			info.ReactionModKeyHydro,
			info.ReactionModKeyCryo,
			info.ReactionModKeyElectro,
			info.ReactionModKeyDendro,
			info.ReactionModKeyFrozen,
		)
	}

	key := fmt.Sprintf("talkingstick-%v", char.Base.Key.String())
	c.Events.Subscribe(event.OnAuraDurabilityAdded, func(args ...any) {
		if _, ok := args[0].(*avatar.Player); ok {
			check()
		}
	}, key)
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		check()
	}, key)

	return w, nil
}

func (w *Weapon) tryBuff(key string, stat attributes.Stat, m []float64, auras ...info.ReactionModKey) {
	if w.core.Player.Active() != w.char.Index() || w.onCD[key] {
		return
	}
	player, ok := w.core.Combat.Player().(*avatar.Player)
	if !ok {
		return
	}
	for _, aura := range auras {
		if player.GetAuraDurability(aura) <= info.ZeroDur {
			continue
		}
		w.onCD[key] = true
		w.char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(key, buffDuration),
			AffectedStat: stat,
			Amount: func() []float64 {
				return m
			},
		})
		// an aura that outlasts the cooldown triggers the buff again
		w.char.QueueCharTask(func() {
			w.onCD[key] = false
			w.tryBuff(key, stat, m, auras...)
		}, buffCD)
		return
	}
}
