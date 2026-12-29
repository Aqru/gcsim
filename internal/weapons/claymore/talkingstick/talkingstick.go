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

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

const (
	buffDur = 15 * 60
	buffCD  = 12 * 60
)

// ATK will be increased by 16% for 15s after being affected by Pyro. This effect can be triggered once every 12s.
// All Elemental DMG Bonus will be increased by 12% for 15s after being affected by Hydro, Cryo, Electro, or Dendro.
// This effect can be triggered once every 12s.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)

	atk := make([]float64, attributes.EndStatType)
	atk[attributes.ATKP] = 0.12 + 0.04*r

	ele := make([]float64, attributes.EndStatType)
	for i := attributes.PyroP; i <= attributes.DendroP; i++ {
		ele[i] = 0.09 + 0.03*r
	}

	checks := []func(){
		auraBuff(c, char, "talkingstick-atk", attributes.ATKP, atk, info.ReactionModKeyPyro),
		auraBuff(c, char, "talkingstick-ele", attributes.NoStat, ele,
			info.ReactionModKeyHydro,
			info.ReactionModKeyCryo,
			info.ReactionModKeyElectro,
			info.ReactionModKeyDendro,
			info.ReactionModKeyFrozen,
		),
	}
	checkAll := func() {
		for _, f := range checks {
			f()
		}
	}

	key := fmt.Sprintf("talkingstick-%v", char.Base.Key.String())
	c.Events.Subscribe(event.OnAuraDurabilityAdded, func(args ...any) {
		if _, ok := args[0].(*avatar.Player); ok {
			checkAll()
		}
	}, key)
	c.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		checkAll()
	}, key)

	return w, nil
}

// auraBuff returns a check that adds the buff if the holder is on field, has one of the auras and
// the cooldown is over. The check also runs when the cooldown ends: an aura that is still there
// triggers the buff again without being reapplied.
func auraBuff(
	c *core.Core,
	char *character.CharWrapper,
	key string,
	stat attributes.Stat,
	m []float64,
	auras ...info.ReactionModKey,
) func() {
	onCD := false
	var check func()
	check = func() {
		if onCD || c.Player.Active() != char.Index() {
			return
		}
		player, ok := c.Combat.Player().(*avatar.Player)
		if !ok {
			return
		}
		for _, a := range auras {
			if player.GetAuraDurability(a) <= info.ZeroDur {
				continue
			}
			onCD = true
			char.QueueCharTask(func() {
				onCD = false
				check()
			}, buffCD)
			char.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag(key, buffDur),
				AffectedStat: stat,
				Amount: func() []float64 {
					return m
				},
			})
			return
		}
	}
	return check
}
