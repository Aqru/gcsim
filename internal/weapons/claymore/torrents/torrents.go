package torrents

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	measureKey  = "torrents-attendants-measure"
	enhancedKey = "torrents-attendants-measure-enhanced"
	measureDur  = 15 * 60
	// index of the holder whose team bonus is in effect: with several holders the latest one replaces the others
	ownerKey = "torrents-owner"
)

type Weapon struct {
	Index int
	init  func()
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

// Init waits for the whole team to exist
func (w *Weapon) Init() error {
	w.init()
	return nil
}

// The equipping character's ATK is increased by 16%. When their Electro attacks hit opponents, they
// gain "Attendant's Measure" for 15s: the Stellar-Conduct reaction DMG dealt by the active party
// member is increased by 20%. While this effect is active, hits from the equipping character's
// attacks that trigger Stellar-Conduct or are considered to deal Stellar-Conduct reaction DMG
// enhance the effect, granting the equipping character an additional 16% ATK and the active party
// member an additional 20% Stellar-Conduct reaction DMG bonus. These effects can be triggered even
// when the equipping character is off-field.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := float64(p.Refine)
	atk := 0.12 + 0.04*r
	bonus := 0.15 + 0.05*r

	m := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("torrents-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			m[attributes.ATKP] = atk
			if char.StatusIsActive(measureKey) && char.StatusIsActive(enhancedKey) {
				m[attributes.ATKP] = 2 * atk
			}
			return m
		},
	})

	// assumed: the enhancement lasts as long as the effect it belongs to
	enhance := func() {
		if char.StatusIsActive(measureKey) {
			if !char.StatusIsActive(enhancedKey) {
				c.Flags.Custom[ownerKey] = float64(char.Index())
			}
			char.AddStatus(enhancedKey, char.StatusDuration(measureKey), true)
		}
	}

	key := fmt.Sprintf("torrents-%v", char.Base.Key.String())
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != char.Index() {
			return
		}
		if atk.Info.Element == attributes.Electro {
			char.AddStatus(measureKey, measureDur, true)
			c.Flags.Custom[ownerKey] = float64(char.Index())
			if char.StatusIsActive(enhancedKey) {
				enhance()
			}
		}
		if atk.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			enhance()
		}
	}, key)
	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		if args[1].(*info.AttackEvent).Info.ActorIndex == char.Index() {
			enhance()
		}
	}, key+"-react")

	w.init = func() {
		for i, other := range c.Player.Chars() {
			other.AddReactBonusMod(character.ReactBonusMod{
				Base: modifier.NewBase(key+"-bonus", -1),
				Amount: func(ai info.AttackInfo) float64 {
					if ai.AttackTag != attacks.AttackTagDirectStellarConduct || c.Player.Active() != i || !char.StatusIsActive(measureKey) ||
						c.Flags.Custom[ownerKey] != float64(char.Index()) {
						return 0
					}
					if char.StatusIsActive(enhancedKey) {
						return 2 * bonus
					}
					return bonus
				},
			})
		}
	}

	return w, nil
}
