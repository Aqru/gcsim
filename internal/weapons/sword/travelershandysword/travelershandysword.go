package travelershandysword

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// Each Elemental Orb or Particle collected restores 1/1.25/1.5/1.75/2% HP.
type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	heal := 0.0075 + float64(p.Refine)*0.0025

	c.Events.Subscribe(event.OnParticleReceived, func(args ...any) {
		// ignore if character not on field
		if c.Player.Active() != char.Index() {
			return
		}
		// one event carries the whole batch, every particle heals; the config may give a fractional count
		for n := args[0].(character.Particle).Num; n > 0; n-- {
			c.Player.Heal(info.HealInfo{
				Caller:  char.Index(),
				Target:  char.Index(),
				Type:    info.HealTypePercent,
				Message: "Traveler's Handy Sword (Proc)",
				Src:     heal * min(n, 1),
			})
		}
	}, fmt.Sprintf("travelershandysword-%v", char.Base.Key.String()))

	return w, nil
}
